import { ChangeDetectionStrategy, Component, input } from '@angular/core';

let proximoId = 0;

/**
 * Marca do Corretor Assistido (a mesma do favicon). O tamanho vem do CSS de quem usa.
 * Em fundo escuro (menu lateral), use `clara`: quadrado branco com o desenho azul.
 */
@Component({
    selector: 'app-logo',
    template: `
        <svg viewBox="0 0 32 32" aria-hidden="true" focusable="false">
            <defs>
                <linearGradient [attr.id]="gradiente" x1="0" y1="0" x2="1" y2="1">
                    <stop offset="0" stop-color="#3b82f6" />
                    <stop offset="1" stop-color="#1e3a8a" />
                </linearGradient>
            </defs>
            <rect width="32" height="32" rx="8" [attr.fill]="clara() ? '#fff' : 'url(#' + gradiente + ')'" />
            <path
                d="M8.5 10h11M8.5 14.5h7"
                fill="none"
                [attr.stroke]="clara() ? '#1d4ed8' : '#fff'"
                [attr.stroke-opacity]="clara() ? 0.55 : 0.7"
                stroke-width="2.4"
                stroke-linecap="round"
            />
            <path
                d="M12 21l4 4 8.5-9.5"
                fill="none"
                [attr.stroke]="clara() ? '#1d4ed8' : '#fff'"
                stroke-width="3.2"
                stroke-linecap="round"
                stroke-linejoin="round"
            />
        </svg>
    `,
    styles: `
        :host {
            display: inline-flex;
            flex: none;
            width: 2rem;
            height: 2rem;
        }

        svg {
            width: 100%;
            height: 100%;
        }
    `,
    changeDetection: ChangeDetectionStrategy.OnPush,
})
export class Logo {
    readonly clara = input(false);

    /** Id único: vários logos na mesma página não podem dividir o gradiente. */
    protected readonly gradiente = `logo-gradiente-${proximoId++}`;
}
