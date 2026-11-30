import { DatePipe } from '@angular/common';
import { ChangeDetectionStrategy, Component, computed, inject, signal } from '@angular/core';
import { RouterLink } from '@angular/router';

import { ChamadaService } from '../../core/alunos/chamada.service';
import { PropostasService } from '../../core/propostas/propostas.service';
import {
    Modalidade,
    ROTULO_MODALIDADE,
    Redacao,
    formatarNota,
    modalidadeDasNotas,
    totalNotas,
} from '../../core/redacoes/redacao.model';
import { RedacoesService } from '../../core/redacoes/redacoes.service';
import { CabecalhoPagina } from '../../shared/cabecalho-pagina/cabecalho-pagina';
import { Esqueleto } from '../../shared/esqueleto/esqueleto';
import { EstadoVazio } from '../../shared/estado-vazio/estado-vazio';
import { Icone } from '../../shared/icone/icone';

type Situacao = 'todas' | 'validar' | 'validadas' | 'devolvidas';

export interface LinhaCorrecao {
    readonly redacao: Redacao;
    readonly aluno: string;
    readonly proposta: string;
    readonly modalidade: Modalidade;
    /** Nota final (do professor) quando todas as notas foram validadas; senão, a sugestão da IA. */
    readonly nota: string;
    readonly maximo: number;
    readonly validada: boolean;
    readonly pendentes: number;
    readonly quando: string;
}

/** Correções: as avaliações já feitas (notas da IA e do professor), com filtros por situação e modalidade. */
@Component({
    selector: 'app-correcoes-page',
    imports: [DatePipe, RouterLink, CabecalhoPagina, Esqueleto, EstadoVazio, Icone],
    templateUrl: './correcoes-page.html',
    styleUrl: './correcoes-page.scss',
    changeDetection: ChangeDetectionStrategy.OnPush,
})
export class CorrecoesPage {
    protected readonly redacoes = inject(RedacoesService);
    private readonly propostas = inject(PropostasService);
    private readonly chamada = inject(ChamadaService);

    protected readonly rotuloModalidade = ROTULO_MODALIDADE;
    protected readonly situacao = signal<Situacao>('todas');
    protected readonly modalidade = signal<Modalidade | ''>('');
    protected readonly turma = signal('');
    protected readonly busca = signal('');

    protected readonly situacoes: readonly { id: Situacao; rotulo: string }[] = [
        { id: 'todas', rotulo: 'Todas' },
        { id: 'validar', rotulo: 'Notas a validar' },
        { id: 'validadas', rotulo: 'Validadas' },
        { id: 'devolvidas', rotulo: 'Devolvidas' },
    ];

    /** Redações já corrigidas pela IA (com notas), da mais recente para a mais antiga, pendências primeiro. */
    protected readonly linhas = computed<LinhaCorrecao[]>(() =>
        this.redacoes
            .redacoes()
            .filter((r) => (r.notas ?? []).length > 0)
            .map((redacao) => {
                const notas = redacao.notas ?? [];
                const professor = totalNotas(notas);
                const ia = totalNotas(notas, false);
                const usada = professor.completo ? professor : ia;

                return {
                    redacao,
                    aluno: this.chamada.rotulo(redacao.aluno),
                    proposta: this.propostas.proposta(redacao.propostaId ?? '')?.tema ?? 'Redação avulsa',
                    modalidade: modalidadeDasNotas(notas),
                    nota: formatarNota(usada.valor, usada.maximo),
                    maximo: usada.maximo,
                    validada: professor.completo,
                    pendentes: notas.filter((n) => n.notaProfessor === null).length,
                    quando: redacao.enviadaEm ?? redacao.criadaEm,
                };
            })
            .sort((a, b) => Number(a.validada) - Number(b.validada) || b.quando.localeCompare(a.quando)),
    );

    protected readonly turmas = computed(() =>
        [...new Set(this.linhas().map((l) => l.redacao.turma))]
            .filter(Boolean)
            .sort((a, b) => a.localeCompare(b, 'pt-BR')),
    );

    protected readonly contagem = computed(() => {
        const linhas = this.linhas();

        return {
            todas: linhas.length,
            validar: linhas.filter((l) => !l.validada).length,
            validadas: linhas.filter((l) => l.validada).length,
            devolvidas: linhas.filter((l) => l.redacao.status === 'devolvida').length,
        } satisfies Record<Situacao, number>;
    });

    /** Médias das notas finais (validadas) por modalidade. */
    protected readonly medias = computed(() =>
        (['enem', 'convencional'] as const).map((modalidade) => {
            const valores = this.linhas()
                .filter((l) => l.validada && l.modalidade === modalidade)
                .map((l) => totalNotas(l.redacao.notas ?? []).valor);
            const media = valores.length ? valores.reduce((s, v) => s + v, 0) / valores.length : null;
            const maximo = modalidade === 'enem' ? 1000 : 10;

            return {
                modalidade,
                quantidade: valores.length,
                media:
                    media === null
                        ? '—'
                        : formatarNota(modalidade === 'enem' ? Math.round(media) : Math.round(media * 10) / 10, maximo),
                maximo,
            };
        }),
    );

    protected readonly filtradas = computed(() => {
        const busca = this.busca().trim().toLowerCase();

        return this.linhas().filter((l) => {
            const situacao = this.situacao();

            return (
                (situacao === 'todas' ||
                    (situacao === 'validar' && !l.validada) ||
                    (situacao === 'validadas' && l.validada) ||
                    (situacao === 'devolvidas' && l.redacao.status === 'devolvida')) &&
                (!this.modalidade() || l.modalidade === this.modalidade()) &&
                (!this.turma() || l.redacao.turma === this.turma()) &&
                (!busca || `${l.aluno} ${l.redacao.titulo} ${l.proposta}`.toLowerCase().includes(busca))
            );
        });
    });

    protected limpar(): void {
        this.situacao.set('todas');
        this.modalidade.set('');
        this.turma.set('');
        this.busca.set('');
    }
}
