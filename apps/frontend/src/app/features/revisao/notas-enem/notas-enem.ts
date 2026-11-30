import { ChangeDetectionStrategy, Component, computed, input, output } from '@angular/core';

import { COMPETENCIAS_ENEM, NIVEIS_ENEM, NotaEnem, totalEnem } from '../../../core/redacoes/redacao.model';
import { NotaValidada } from '../../../core/redacoes/redacoes.api';
import { Icone } from '../../../shared/icone/icone';

/**
 * Notas das competências do ENEM na mesa de revisão: a IA sugere (marcada com um ponto)
 * e o professor escolhe a nota final de cada competência.
 */
@Component({
    selector: 'app-notas-enem',
    imports: [Icone],
    templateUrl: './notas-enem.html',
    styleUrl: './notas-enem.scss',
    changeDetection: ChangeDetectionStrategy.OnPush,
})
export class NotasEnem {
    readonly notas = input.required<readonly NotaEnem[]>();
    /** Devolutiva já registrada: só leitura. */
    readonly bloqueado = input(false);
    readonly ocupada = input(false);
    readonly validar = output<NotaValidada[]>();

    protected readonly niveis = NIVEIS_ENEM;

    protected readonly linhas = computed(() =>
        this.notas().map((nota) => ({
            nota,
            competencia: COMPETENCIAS_ENEM.find((c) => c.numero === nota.competencia),
        })),
    );
    protected readonly pendentes = computed(() => this.notas().filter((n) => n.notaProfessor === null).length);
    protected readonly totalIa = computed(() => totalEnem(this.notas(), false));
    protected readonly totalProfessor = computed(() => totalEnem(this.notas()));

    protected escolher(nota: NotaEnem, nivel: number): void {
        // Clicar de novo na nota escolhida desfaz a validação.
        this.validar.emit([{ competencia: nota.competencia, nota: nota.notaProfessor === nivel ? null : nivel }]);
    }

    protected aceitarSugestoes(): void {
        this.validar.emit(
            this.notas()
                .filter((n) => n.notaProfessor === null)
                .map((n) => ({ competencia: n.competencia, nota: n.notaIa })),
        );
    }
}
