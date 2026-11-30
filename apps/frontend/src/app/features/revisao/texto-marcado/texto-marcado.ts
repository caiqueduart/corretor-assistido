import { NgTemplateOutlet } from '@angular/common';
import { ChangeDetectionStrategy, Component, computed, input, output } from '@angular/core';

import { linhasDaFolha, segmentar } from '../../../core/redacoes/analise';
import { Apontamento, textoFinal } from '../../../core/redacoes/redacao.model';

const ROTULO_DECISAO = {
    aceita: 'aceito por você',
    ajustada: 'ajustado por você',
    recusada: 'recusado por você',
} as const;

/**
 * Texto do aluno com os apontamentos no lugar.
 * A lápis (grafite) o que a IA sugeriu; a caneta o que o professor validou; riscado em vermelho o que recusou.
 */
@Component({
    selector: 'app-texto-marcado',
    imports: [NgTemplateOutlet],
    templateUrl: './texto-marcado.html',
    styleUrl: './texto-marcado.scss',
    changeDetection: ChangeDetectionStrategy.OnPush,
})
export class TextoMarcado {
    readonly conteudo = input.required<string>();
    readonly apontamentos = input.required<readonly Apontamento[]>();
    readonly selecionadoId = input<string | null>(null);
    /** Na devolutiva só aparecem as correções validadas, sem marcas interativas. */
    readonly somenteValidados = input(false);
    /** Mostra o texto como na folha de redação, com as linhas numeradas. */
    readonly numerado = input(true);
    /** Última linha considerada (30 no modelo ENEM); as seguintes aparecem marcadas. Null = sem limite. */
    readonly limite = input<number | null>(null);

    readonly selecionar = output<string>();

    protected readonly trechos = computed(() => segmentar(this.conteudo(), this.apontamentos()));
    protected readonly linhas = computed(() => linhasDaFolha(this.conteudo(), this.apontamentos()));

    protected readonly textoFinal = textoFinal;

    protected rotulo(apontamento: Apontamento, indice: number): string {
        const situacao = apontamento.decisao ? ROTULO_DECISAO[apontamento.decisao] : 'sugestão da IA, a decidir';

        return `Apontamento ${indice + 1}: “${apontamento.trecho}” para “${textoFinal(apontamento)}”, ${situacao}`;
    }
}
