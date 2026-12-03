import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';

import { apontamentosDaDevolutiva } from '../../../core/redacoes/analise';
import {
    Redacao,
    explicacaoFinal,
    formatarNota,
    melhorarFinal,
    modalidadeDasNotas,
    sugestaoFinal,
    textoFinal,
    totalNotas,
} from '../../../core/redacoes/redacao.model';
import { TextoMarcado } from '../texto-marcado/texto-marcado';

/** O que o aluno recebe: só as correções validadas e o recado do professor. */
@Component({
    selector: 'app-devolutiva',
    imports: [TextoMarcado],
    templateUrl: './devolutiva.html',
    styleUrl: './devolutiva.scss',
    changeDetection: ChangeDetectionStrategy.OnPush,
})
export class Devolutiva {
    readonly redacao = input.required<Redacao>();

    protected readonly validados = computed(() => apontamentosDaDevolutiva(this.redacao()));
    protected readonly ocultos = computed(() => this.redacao().apontamentos.length - this.validados().length);

    /** Só as notas validadas pelo professor chegam ao aluno, com os textos que ele revisou. */
    protected readonly notas = computed(() =>
        (this.redacao().notas ?? []).flatMap((n) =>
            n.notaProfessor === null
                ? []
                : [{ ...n, nota: n.notaProfessor, melhorar: melhorarFinal(n), sugestao: sugestaoFinal(n) }],
        ),
    );
    protected readonly total = computed(() => totalNotas(this.redacao().notas ?? []));
    protected readonly enem = computed(() => modalidadeDasNotas(this.redacao().notas ?? []) === 'enem');
    protected readonly notasFaltando = computed(() => (this.redacao().notas ?? []).length - this.notas().length);

    /** Itens com algo a melhorar ou sugestão, para a reescrita. */
    protected readonly melhorias = computed(() => this.notas().filter((n) => n.melhorar || n.sugestao));

    protected readonly textoFinal = textoFinal;
    protected readonly explicacaoFinal = explicacaoFinal;
    protected readonly formatar = formatarNota;
}
