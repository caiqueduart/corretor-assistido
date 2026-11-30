import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';

import { tituloCompetencia } from '../../core/redacoes/redacao.model';

export interface NotaCompetencia {
    readonly competencia: number;
    readonly nota: number;
}

/** Quadro só de leitura com as notas das competências do ENEM e o total (0 a 1000). */
@Component({
    selector: 'app-quadro-enem',
    template: `
        <p class="quadro__total">
            <span class="quadro__numero">{{ total() }}</span>
            <span class="quadro__de">de 1000</span>
        </p>
        <ol class="quadro__lista">
            @for (n of notas(); track n.competencia) {
                <li class="quadro__item">
                    <span class="quadro__nome"
                        ><span class="quadro__c">C{{ n.competencia }}</span
                        >{{ titulo(n.competencia) }}</span
                    >
                    <span class="quadro__nota">{{ n.nota }}</span>
                    <span class="progresso quadro__barra" aria-hidden="true">
                        <span class="progresso__barra" [style.width.%]="n.nota / 2"></span>
                    </span>
                </li>
            }
        </ol>
    `,
    styles: `
        :host {
            display: grid;
            gap: var(--space-3);
        }

        .quadro__total {
            display: flex;
            align-items: baseline;
            gap: var(--space-1);
        }

        .quadro__numero {
            font-size: var(--text-2xl, 1.75rem);
            font-weight: var(--weight-semibold);
            font-variant-numeric: tabular-nums;
            color: var(--primary-soft-text);
        }

        .quadro__de {
            color: var(--text-muted);
            font-size: var(--text-sm);
        }

        .quadro__lista {
            display: grid;
            gap: var(--space-2);
            margin: 0;
            padding: 0;
            list-style: none;
        }

        .quadro__item {
            display: grid;
            grid-template-columns: 1fr auto;
            column-gap: var(--space-2);
            font-size: var(--text-sm);
        }

        .quadro__c {
            margin-right: var(--space-1);
            color: var(--text-muted);
            font-size: var(--text-xs);
            font-weight: var(--weight-semibold);
        }

        .quadro__nota {
            font-weight: var(--weight-semibold);
            font-variant-numeric: tabular-nums;
        }

        .quadro__barra {
            grid-column: 1 / -1;
        }
    `,
    changeDetection: ChangeDetectionStrategy.OnPush,
})
export class QuadroEnem {
    readonly notas = input.required<readonly NotaCompetencia[]>();

    protected readonly total = computed(() => this.notas().reduce((soma, n) => soma + n.nota, 0));
    protected readonly titulo = tituloCompetencia;
}
