import { ChangeDetectionStrategy, Component, input } from '@angular/core';

import { formatarNota } from '../../core/redacoes/redacao.model';

export interface NotaQuadro {
    readonly chave: string;
    readonly titulo: string;
    readonly nota: number;
    readonly notaMaxima: number;
    readonly justificativa?: string;
    readonly melhorar?: string;
    readonly sugestao?: string;
}

/**
 * Quadro só de leitura com as notas por item (competências do ENEM ou critérios
 * convencionais) e a nota da redação. Com `detalhes`, mostra o que melhorar e a sugestão.
 */
@Component({
    selector: 'app-quadro-notas',
    template: `
        <p class="quadro__total">
            <span class="quadro__numero">{{ formatar(total().valor, total().maximo) }}</span>
            <span class="quadro__de">de {{ total().maximo }}</span>
        </p>
        <ol class="quadro__lista">
            @for (n of notas(); track n.chave) {
                <li class="quadro__item">
                    <span class="quadro__nome">{{ n.titulo }}</span>
                    <span class="quadro__nota"
                        >{{ n.nota }}<span class="quadro__max">/{{ n.notaMaxima }}</span></span
                    >
                    <span class="progresso quadro__barra" aria-hidden="true">
                        <span class="progresso__barra" [style.width.%]="(100 * n.nota) / n.notaMaxima"></span>
                    </span>
                    @if (detalhes()) {
                        @if (n.justificativa) {
                            <span class="quadro__texto">{{ n.justificativa }}</span>
                        }
                        @if (n.melhorar) {
                            <span class="quadro__texto"><strong>A melhorar:</strong> {{ n.melhorar }}</span>
                        }
                        @if (n.sugestao) {
                            <span class="quadro__texto"><strong>Sugestão:</strong> {{ n.sugestao }}</span>
                        }
                    }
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
            font-size: 1.75rem;
            font-weight: var(--weight-semibold);
            font-variant-numeric: tabular-nums;
            color: var(--primary-soft-text);
        }

        .quadro__de,
        .quadro__max,
        .quadro__texto {
            color: var(--text-muted);
            font-size: var(--text-sm);
        }

        .quadro__lista {
            display: grid;
            gap: var(--space-3);
            margin: 0;
            padding: 0;
            list-style: none;
        }

        .quadro__item {
            display: grid;
            grid-template-columns: 1fr auto;
            column-gap: var(--space-2);
            row-gap: var(--space-1);
            font-size: var(--text-sm);
        }

        .quadro__nota {
            font-weight: var(--weight-semibold);
            font-variant-numeric: tabular-nums;
        }

        .quadro__max {
            font-weight: var(--weight-regular);
        }

        .quadro__barra,
        .quadro__texto {
            grid-column: 1 / -1;
        }

        .quadro__texto strong {
            color: var(--text);
            font-weight: var(--weight-medium);
        }
    `,
    changeDetection: ChangeDetectionStrategy.OnPush,
})
export class QuadroNotas {
    readonly notas = input.required<readonly NotaQuadro[]>();
    /** Nota da redação (soma no ENEM, média ponderada na convencional). */
    readonly total = input.required<{ valor: number; maximo: number }>();
    readonly detalhes = input(false);

    protected readonly formatar = formatarNota;
}
