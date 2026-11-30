import { Apontamento, Redacao, contarPalavras, foiValidado, quebrarLinhas, textoFinal } from './redacao.model';

export type Trecho =
    | { readonly tipo: 'texto'; readonly texto: string }
    | { readonly tipo: 'apontamento'; readonly apontamento: Apontamento; readonly indice: number };

/** Quebra o texto em trechos simples e trechos apontados, na ordem de leitura. */
export function segmentar(conteudo: string, apontamentos: readonly Apontamento[]): Trecho[] {
    const trechos: Trecho[] = [];
    let posicao = 0;

    apontamentos.forEach((apontamento, indice) => {
        if (apontamento.inicio > posicao) {
            trechos.push({ tipo: 'texto', texto: conteudo.slice(posicao, apontamento.inicio) });
        }

        trechos.push({ tipo: 'apontamento', apontamento, indice });
        posicao = apontamento.fim;
    });

    if (posicao < conteudo.length) {
        trechos.push({ tipo: 'texto', texto: conteudo.slice(posicao) });
    }

    return trechos;
}

export interface LinhaFolha {
    /** 1, 2, 3... como na folha de redação. */
    readonly numero: number;
    readonly trechos: readonly Trecho[];
}

/**
 * Distribui os trechos pelas linhas da folha. Um apontamento fica inteiro na linha em que começa;
 * os espaços e quebras entre linhas saem (cada linha é desenhada separada).
 */
export function linhasDaFolha(conteudo: string, apontamentos: readonly Apontamento[]): LinhaFolha[] {
    const linhas = quebrarLinhas(conteudo);
    const trechosPorLinha: Trecho[][] = linhas.map(() => []);
    const linhaDe = (posicao: number) => {
        let indice = 0;

        while (indice + 1 < linhas.length && linhas[indice + 1].inicio <= posicao) {
            indice++;
        }

        return indice;
    };
    let posicao = 0;

    for (const trecho of segmentar(conteudo, apontamentos)) {
        if (trecho.tipo === 'apontamento') {
            trechosPorLinha[linhaDe(trecho.apontamento.inicio)]?.push(trecho);
            posicao = trecho.apontamento.fim;
            continue;
        }

        const fim = posicao + trecho.texto.length;

        linhas.forEach((linha, indice) => {
            const de = Math.max(posicao, linha.inicio);
            const ate = Math.min(fim, linha.fim);

            if (ate > de) {
                trechosPorLinha[indice].push({ tipo: 'texto', texto: conteudo.slice(de, ate) });
            }
        });

        posicao = fim;
    }

    return trechosPorLinha.map((trechos, indice) => ({ numero: indice + 1, trechos }));
}

/** O que o estudante recebe: só os apontamentos validados pelo professor. */
export function apontamentosDaDevolutiva(redacao: Redacao): Apontamento[] {
    return redacao.apontamentos.filter(foiValidado);
}

export function textoCorrigido(redacao: Redacao): string {
    let resultado = '';
    let posicao = 0;

    for (const apontamento of redacao.apontamentos) {
        resultado += redacao.conteudo.slice(posicao, apontamento.inicio);
        resultado += foiValidado(apontamento) ? textoFinal(apontamento) : apontamento.trecho;
        posicao = apontamento.fim;
    }

    return resultado + redacao.conteudo.slice(posicao);
}

export interface ContagemDecisoes {
    readonly aceitas: number;
    readonly ajustadas: number;
    readonly recusadas: number;
    readonly pendentes: number;
    readonly total: number;
}

export function contarDecisoes(apontamentos: readonly Apontamento[]): ContagemDecisoes {
    const contar = (decisao: Apontamento['decisao']) =>
        apontamentos.filter((apontamento) => apontamento.decisao === decisao).length;

    return {
        aceitas: contar('aceita'),
        ajustadas: contar('ajustada'),
        recusadas: contar('recusada'),
        pendentes: contar(null),
        total: apontamentos.length,
    };
}

/** Desvios validados pelo professor a cada 100 palavras. */
export function desviosPor100Palavras(redacao: Redacao): number {
    const palavras = Math.max(1, contarPalavras(redacao.conteudo));

    return (100 * apontamentosDaDevolutiva(redacao).length) / palavras;
}

export interface SituacaoDesvio {
    readonly apontamento: Apontamento;
    /** O trecho original ainda aparece na versão seguinte. */
    readonly persistiu: boolean;
}

/** Para cada desvio validado na versão anterior, verifica se ele ainda aparece na reescrita. */
export function compararVersoes(anterior: Redacao, reescrita: Redacao): SituacaoDesvio[] {
    return apontamentosDaDevolutiva(anterior).map((apontamento) => ({
        apontamento,
        persistiu: new RegExp(`(^|[^\\p{L}])${escaparRegex(apontamento.trecho)}([^\\p{L}]|$)`, 'u').test(
            reescrita.conteudo,
        ),
    }));
}

function escaparRegex(texto: string): string {
    return texto.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}
