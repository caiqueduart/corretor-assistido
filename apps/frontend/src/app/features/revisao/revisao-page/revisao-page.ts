import { DatePipe } from '@angular/common';
import {
    ChangeDetectionStrategy,
    Component,
    computed,
    effect,
    inject,
    input,
    signal,
    untracked,
    viewChildren,
} from '@angular/core';
import { Title } from '@angular/platform-browser';
import { RouterLink } from '@angular/router';

import { apontamentosDaDevolutiva, contarDecisoes } from '../../../core/redacoes/analise';
import {
    avisoLinhas,
    contarLinhas,
    formatarNota,
    LINHAS_ENEM,
    notasPendentes,
    totalNotas,
} from '../../../core/redacoes/redacao.model';
import { NotaValidada } from '../../../core/redacoes/redacoes.api';
import { RedacoesService } from '../../../core/redacoes/redacoes.service';
import { AvisosService } from '../../../core/ui/avisos.service';
import { ConfirmacaoService } from '../../../core/ui/confirmacao.service';
import { Icone } from '../../../shared/icone/icone';
import { ApontamentoItem, EventoDecisao } from '../apontamento-item/apontamento-item';
import { Devolutiva } from '../devolutiva/devolutiva';
import { TextoMarcado } from '../texto-marcado/texto-marcado';
import { Esqueleto } from '../../../shared/esqueleto/esqueleto';
import { NotasAvaliacao } from '../notas-avaliacao/notas-avaliacao';

/** Etapas do painel de correção. */
type Visao = 'texto' | 'notas' | 'recado';

@Component({
    selector: 'app-revisao-page',
    imports: [RouterLink, DatePipe, Icone, TextoMarcado, ApontamentoItem, Devolutiva, Esqueleto, NotasAvaliacao],
    templateUrl: './revisao-page.html',
    styleUrls: ['./revisao-page.scss', './mesa.scss', './trabalho.scss'],
    changeDetection: ChangeDetectionStrategy.OnPush,
    host: { '(document:keydown)': 'atalho($event)' },
})
export class RevisaoPage {
    protected readonly redacoes = inject(RedacoesService);
    private readonly titulo = inject(Title);
    private readonly avisos = inject(AvisosService);
    private readonly confirmacao = inject(ConfirmacaoService);

    /** Vem do parâmetro `:id` da rota. */
    readonly id = input.required<string>();

    protected readonly redacao = this.redacoes.redacao(this.id);
    protected readonly selecionadoId = signal<string | null>(null);
    protected readonly visao = signal<Visao>('texto');
    /** Mostra a devolutiva como o aluno vai receber, no lugar da área de trabalho. */
    protected readonly confirmandoEnvio = signal(false);
    protected readonly erro = signal<string | null>(null);

    private readonly itens = viewChildren(ApontamentoItem);

    protected readonly apontamentos = computed(() => this.redacao()?.apontamentos ?? []);
    protected readonly decisoes = computed(() => contarDecisoes(this.apontamentos()));
    protected readonly validados = computed(() => {
        const redacao = this.redacao();

        return redacao ? apontamentosDaDevolutiva(redacao).length : 0;
    });
    protected readonly ocupada = computed(() => this.redacoes.ocupada(this.id()));
    protected readonly notas = computed(() => this.redacao()?.notas ?? []);
    protected readonly notasFaltando = computed(() => {
        const redacao = this.redacao();

        return redacao ? notasPendentes(redacao) : 0;
    });
    protected readonly total = computed(() => totalNotas(this.notas()));
    /** No resumo: a nota do professor quando todas foram validadas; antes disso, a sugestão da IA. */
    protected readonly notaExibida = computed(() =>
        this.total().completo ? this.total() : totalNotas(this.notas(), false),
    );
    /** Linhas que o texto ocupa na folha de redação (as mesmas numeradas no texto). */
    protected readonly linhas = computed(() => contarLinhas(this.redacao()?.conteudo ?? ''));
    /** No modelo ENEM, a folha termina na linha 30. */
    protected readonly limiteLinhas = computed(() =>
        this.redacao()?.modalidade === 'enem' ? LINHAS_ENEM.maximo : null,
    );
    /** No modelo ENEM, avisa quando o texto foge de 20 a 30 linhas (sem bloquear). */
    protected readonly avisoLinhas = computed(() =>
        this.redacao()?.modalidade === 'enem' ? avisoLinhas(this.linhas()) : null,
    );
    protected readonly formatarNota = formatarNota;

    constructor() {
        // Ao abrir uma redação, começa pelo primeiro apontamento sem decisão.
        effect(() => {
            const apontamentos = this.apontamentos();

            untracked(() => {
                if (!apontamentos.some((apontamento) => apontamento.id === this.selecionadoId())) {
                    this.selecionadoId.set((apontamentos.find((a) => !a.decisao) ?? apontamentos[0])?.id ?? null);
                }
            });
        });
    }

    /**
     * Abre a impressão do navegador só com a devolutiva (bloco `revisao__pdf`), para salvar em PDF e
     * entregar ao aluno. O título da página vira o nome sugerido do arquivo.
     */
    protected gerarPdf(): void {
        const redacao = this.redacao();

        if (!redacao) {
            return;
        }

        const anterior = this.titulo.getTitle();

        this.titulo.setTitle(`Devolutiva ${redacao.aluno} - ${redacao.titulo || 'redação'}`);
        window.print();
        this.titulo.setTitle(anterior);
    }

    protected selecionar(apontamentoId: string, rolar = false): void {
        this.selecionadoId.set(apontamentoId);

        if (rolar) {
            document
                .getElementById(`apontamento-${apontamentoId}`)
                ?.scrollIntoView({ block: 'nearest', behavior: 'smooth' });
        }
    }

    protected async decidir(apontamentoId: string, evento: EventoDecisao): Promise<void> {
        this.erro.set(null);

        if (evento.decisao) {
            this.avancar(apontamentoId);
        }

        try {
            await this.redacoes.decidir(
                this.id(),
                apontamentoId,
                evento.decisao,
                evento.textoProfessor,
                evento.explicacao,
            );
        } catch (erro) {
            this.mostrarErro(erro);
        }
    }

    protected async decidirPendentes(decisao: 'aceita' | 'recusada'): Promise<void> {
        const pendentes = this.decisoes().pendentes;

        // Recusar em lote descarta o trabalho da IA: confirma antes.
        if (
            decisao === 'recusada' &&
            !(await this.confirmacao.confirmar({
                titulo: `Recusar ${pendentes === 1 ? 'o apontamento restante' : `os ${pendentes} apontamentos restantes`}?`,
                texto: 'Eles não vão aparecer na devolutiva. Você ainda pode mudar cada decisão antes de registrar.',
                confirmar: 'Recusar',
                perigo: true,
            }))
        ) {
            return;
        }

        await this.tentar(() => this.redacoes.decidirPendentes(this.id(), decisao));
    }

    protected async corrigirComIa(): Promise<void> {
        if (await this.tentar(() => this.redacoes.corrigirComIa(this.id()))) {
            const n = this.apontamentos().length;
            this.avisos.mostrar('Correção pronta', {
                texto: n
                    ? `${n} ${n === 1 ? 'apontamento' : 'apontamentos'} para você revisar.`
                    : 'A IA não encontrou desvios.',
            });
        }
    }

    protected async validarNotas(notas: NotaValidada[]): Promise<void> {
        await this.tentar(() => this.redacoes.validarNotas(this.id(), notas));
    }

    /** Etapas da correção, com o que falta em cada uma. */
    protected readonly etapas = computed(() => {
        const pendentes = this.decisoes().pendentes;

        return [
            { id: 'texto' as const, rotulo: 'Correções', pendentes, feita: pendentes === 0 },
            {
                id: 'notas' as const,
                rotulo: 'Notas',
                pendentes: this.notasFaltando(),
                feita: this.notas().length > 0 && this.notasFaltando() === 0,
            },
            {
                id: 'recado' as const,
                rotulo: 'Recado',
                pendentes: 0,
                feita: !!this.redacao()?.comentarioProfessor.trim(),
            },
        ];
    });

    /** O que ainda impede o registro, ou null quando está tudo pronto. */
    protected readonly pendencias = computed(() => {
        const plural = (n: number, um: string, varios: string) => (n === 1 ? `1 ${um}` : `${n} ${varios}`);
        const partes = [
            this.decisoes().pendentes ? plural(this.decisoes().pendentes, 'correção', 'correções') : '',
            this.notasFaltando() ? plural(this.notasFaltando(), 'nota', 'notas') : '',
        ].filter(Boolean);

        return partes.length ? `Faltam ${partes.join(' e ')} para registrar.` : null;
    });

    /** Leva à etapa (correções ou notas) a partir do resumo do topo. */
    protected irPara(visao: Visao): void {
        this.visao.set(visao);
        document.querySelector('.trabalho')?.scrollIntoView({ block: 'start', behavior: 'smooth' });
    }

    /** Corrige de novo uma redação em revisão (ex.: corrigida antes das notas). Refaz as decisões. */
    protected async corrigirDeNovo(): Promise<void> {
        const sim = await this.confirmacao.confirmar({
            titulo: 'Corrigir de novo?',
            texto: 'A IA refaz os apontamentos e sugere as notas. As decisões já tomadas nesta redação serão descartadas.',
            confirmar: 'Corrigir de novo',
        });

        if (sim) {
            await this.corrigirComIa();
        }
    }

    protected async salvarComentario(comentario: string): Promise<void> {
        if (comentario !== this.redacao()?.comentarioProfessor) {
            await this.tentar(() => this.redacoes.salvarComentario(this.id(), comentario));
        }
    }

    protected async enviar(): Promise<void> {
        if (await this.tentar(() => this.redacoes.enviarDevolutiva(this.id()))) {
            this.avisos.mostrar('Devolutiva registrada', {
                texto: 'Agora você pode gerar o PDF para entregar ao aluno.',
            });
        }
        this.confirmandoEnvio.set(false);
    }

    protected atalho(evento: KeyboardEvent): void {
        const alvo = evento.target as HTMLElement;

        if (
            this.redacao()?.status !== 'em-revisao' ||
            this.visao() !== 'texto' ||
            evento.ctrlKey ||
            evento.metaKey ||
            evento.altKey ||
            alvo.closest('input, textarea, select')
        ) {
            return;
        }

        const atual = this.selecionadoId();
        const tecla = evento.key.toLowerCase();

        if (tecla === 'arrowdown' || tecla === 'j' || tecla === 'arrowup' || tecla === 'k') {
            evento.preventDefault();
            this.mover(tecla === 'arrowdown' || tecla === 'j' ? 1 : -1);
        } else if (atual && (tecla === 'a' || tecla === 'r')) {
            evento.preventDefault();
            void this.decidir(atual, { decisao: tecla === 'a' ? 'aceita' : 'recusada' });
        } else if (atual && tecla === 'e') {
            evento.preventDefault();
            this.itens()
                .find((item) => item.apontamento().id === atual)
                ?.abrirAjuste();
        }
    }

    private mover(passo: number): void {
        const lista = this.apontamentos();
        const indice = lista.findIndex((apontamento) => apontamento.id === this.selecionadoId());
        const proximo = lista[Math.min(lista.length - 1, Math.max(0, indice + passo))];

        if (proximo) {
            this.selecionar(proximo.id, true);
        }
    }

    /** Depois de decidir, segue para o próximo apontamento sem decisão. */
    private avancar(decididoId: string): void {
        const lista = this.apontamentos();
        const indice = lista.findIndex((apontamento) => apontamento.id === decididoId);
        const proximo = [...lista.slice(indice + 1), ...lista.slice(0, indice)].find((a) => !a.decisao);

        if (proximo) {
            this.selecionar(proximo.id, true);
        }
    }

    /** Executa a ação e mostra o erro na tela; devolve se deu certo. */
    private async tentar(acao: () => Promise<void>): Promise<boolean> {
        this.erro.set(null);

        try {
            await acao();
            return true;
        } catch (erro) {
            this.mostrarErro(erro);
            return false;
        }
    }

    private mostrarErro(erro: unknown): void {
        this.erro.set(erro instanceof Error ? erro.message : 'Algo deu errado. Tente de novo.');
    }
}
