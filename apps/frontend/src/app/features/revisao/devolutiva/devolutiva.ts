import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';

import { apontamentosDaDevolutiva } from '../../../core/redacoes/analise';
import { Redacao, textoFinal } from '../../../core/redacoes/redacao.model';
import { QuadroEnem } from '../../../shared/quadro-enem/quadro-enem';
import { TextoMarcado } from '../texto-marcado/texto-marcado';

/** O que o aluno recebe: só as correções validadas e o recado do professor. */
@Component({
    selector: 'app-devolutiva',
    imports: [TextoMarcado, QuadroEnem],
    templateUrl: './devolutiva.html',
    styleUrl: './devolutiva.scss',
    changeDetection: ChangeDetectionStrategy.OnPush,
})
export class Devolutiva {
    readonly redacao = input.required<Redacao>();

    protected readonly validados = computed(() => apontamentosDaDevolutiva(this.redacao()));
    protected readonly ocultos = computed(() => this.redacao().apontamentos.length - this.validados().length);

    /** Só as notas do ENEM validadas pelo professor chegam ao aluno. */
    protected readonly notasEnem = computed(() =>
        (this.redacao().notasEnem ?? []).flatMap((n) =>
            n.notaProfessor === null ? [] : [{ competencia: n.competencia, nota: n.notaProfessor }],
        ),
    );
    protected readonly notasFaltando = computed(
        () => (this.redacao().notasEnem ?? []).length - this.notasEnem().length,
    );

    protected readonly textoFinal = textoFinal;
}
