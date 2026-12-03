import { ChangeDetectionStrategy, Component, computed, input, output } from '@angular/core';

import {
    NotaItem,
    descricaoItem,
    formatarNota,
    melhorarFinal,
    modalidadeDasNotas,
    niveisDe,
    sugestaoFinal,
    totalNotas,
} from '../../../core/redacoes/redacao.model';
import { NotaValidada } from '../../../core/redacoes/redacoes.api';
import { Icone } from '../../../shared/icone/icone';

/**
 * Notas por item na mesa de revisão (competências do ENEM ou critérios convencionais):
 * a IA sugere (marcada com um ponto) e o professor escolhe a nota final de cada item.
 * Nos detalhes, a justificativa da IA é só leitura (não vai ao aluno); o "a melhorar" e a
 * sugestão vêm da IA e o professor pode reescrever ou apagar antes de irem ao aluno.
 */
@Component({
    selector: 'app-notas-avaliacao',
    imports: [Icone],
    templateUrl: './notas-avaliacao.html',
    styleUrl: './notas-avaliacao.scss',
    changeDetection: ChangeDetectionStrategy.OnPush,
})
export class NotasAvaliacao {
    readonly notas = input.required<readonly NotaItem[]>();
    /** Devolutiva já registrada: só leitura. */
    readonly bloqueado = input(false);
    readonly ocupada = input(false);
    readonly validar = output<NotaValidada[]>();

    protected readonly enem = computed(() => modalidadeDasNotas(this.notas()) === 'enem');
    protected readonly linhas = computed(() =>
        this.notas().map((nota) => ({ nota, descricao: descricaoItem(nota.chave), niveis: niveisDe(nota.notaMaxima) })),
    );
    protected readonly pendentes = computed(() => this.notas().filter((n) => n.notaProfessor === null).length);
    protected readonly totalIa = computed(() => totalNotas(this.notas(), false));
    protected readonly totalProfessor = computed(() => totalNotas(this.notas()));

    protected readonly formatar = formatarNota;
    protected readonly melhorarFinal = melhorarFinal;
    protected readonly sugestaoFinal = sugestaoFinal;

    protected escolher(nota: NotaItem, nivel: number): void {
        // Clicar de novo na nota escolhida desfaz a validação.
        this.validar.emit([{ chave: nota.chave, nota: nota.notaProfessor === nivel ? null : nivel }]);
    }

    /** Salva o texto revisado ao sair do campo; a nota fica como está. */
    protected salvarTexto(nota: NotaItem, campo: 'melhorar' | 'sugestao', valor: string): void {
        const atual = campo === 'melhorar' ? melhorarFinal(nota) : sugestaoFinal(nota);
        if (valor.trim() === atual.trim()) {
            return;
        }
        this.validar.emit([{ chave: nota.chave, nota: nota.notaProfessor, [campo]: valor }]);
    }

    protected aceitarSugestoes(): void {
        this.validar.emit(
            this.notas()
                .filter((n) => n.notaProfessor === null)
                .map((n) => ({ chave: n.chave, nota: n.notaIa })),
        );
    }
}
