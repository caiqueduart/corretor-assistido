import {
    ChangeDetectionStrategy,
    Component,
    ElementRef,
    afterRenderEffect,
    input,
    output,
    signal,
    viewChild,
} from '@angular/core';

import { Apontamento, Decisao, explicacaoFinal, textoFinal } from '../../../core/redacoes/redacao.model';
import { Icone } from '../../../shared/icone/icone';

export interface EventoDecisao {
    readonly decisao: Decisao | null;
    readonly textoProfessor?: string;
    /** Explicação reescrita pelo professor (ausente: vale a da IA). */
    readonly explicacao?: string;
}

const SITUACAO = {
    aceita: 'Aceito',
    ajustada: 'Ajustado',
    recusada: 'Recusado',
} as const;

/** Um apontamento da IA e as três decisões possíveis do professor. */
@Component({
    selector: 'app-apontamento-item',
    imports: [Icone],
    templateUrl: './apontamento-item.html',
    styleUrl: './apontamento-item.scss',
    changeDetection: ChangeDetectionStrategy.OnPush,
    host: {
        '[class.selecionado]': 'selecionado()',
        '[class]': "'decisao-' + (apontamento().decisao ?? 'pendente')",
    },
})
export class ApontamentoItem {
    readonly apontamento = input.required<Apontamento>();
    readonly numero = input.required<number>();
    readonly selecionado = input(false);
    readonly bloqueado = input(false);

    readonly selecionar = output<void>();
    readonly decidir = output<EventoDecisao>();

    protected readonly ajustando = signal(false);
    private readonly campoAjuste = viewChild<ElementRef<HTMLInputElement>>('campoAjuste');

    protected readonly textoFinal = textoFinal;
    protected readonly explicacaoFinal = explicacaoFinal;
    protected readonly situacao = SITUACAO;

    constructor() {
        afterRenderEffect(() => {
            this.campoAjuste()?.nativeElement.focus();
        });
    }

    /** Clicar de novo na decisão já escolhida desfaz. */
    protected alternar(decisao: Exclude<Decisao, 'ajustada'>): void {
        this.ajustando.set(false);
        const item = this.apontamento();
        // Aceitar mantém a explicação que o professor já tiver reescrito.
        this.decidir.emit(
            item.decisao === decisao
                ? { decisao: null }
                : { decisao, explicacao: decisao === 'aceita' ? (item.explicacaoProfessor ?? undefined) : undefined },
        );
    }

    abrirAjuste(): void {
        this.selecionar.emit();
        this.ajustando.set(true);
    }

    protected salvarAjuste(valor: string, explicacaoDigitada: string): void {
        const texto = valor.trim();

        if (!texto) {
            return;
        }

        const item = this.apontamento();
        // Igual à da IA: não guarda cópia; vazio: a correção vai ao aluno sem explicação.
        const explicacao = explicacaoDigitada.trim() === item.explicacao.trim() ? undefined : explicacaoDigitada.trim();

        this.ajustando.set(false);
        this.decidir.emit(
            texto === item.sugestaoIa
                ? { decisao: 'aceita', explicacao }
                : { decisao: 'ajustada', textoProfessor: texto, explicacao },
        );
    }

    protected cancelarAjuste(): void {
        this.ajustando.set(false);
    }
}
