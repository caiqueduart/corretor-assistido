/** Critério de correção. Os ativos são definidos pelo admin (`/api/config`). */
export type Criterio = string;

/** Perfil sociolinguístico. A lista é definida pelo admin (`/api/config`). */
export type PerfilSociolinguistico = string;

/**
 * aguardando-ia: importada, ainda sem correção.
 * corrigindo: a IA está processando.
 * em-revisao: a IA já apontou; o professor decide.
 * devolvida: o professor validou e enviou ao estudante.
 */
export type StatusRedacao = 'aguardando-ia' | 'corrigindo' | 'em-revisao' | 'devolvida';

export type Decisao = 'aceita' | 'ajustada' | 'recusada';

export interface Apontamento {
    readonly id: string;
    readonly criterio: Criterio;
    /** Trecho exato do texto do estudante. */
    readonly trecho: string;
    readonly inicio: number;
    readonly fim: number;
    readonly sugestaoIa: string;
    readonly explicacao: string;
    /** A IA indicou que a forma é própria de uma variedade linguística, não um erro de escrita. */
    readonly variacaoLinguistica: boolean;
    readonly decisao: Decisao | null;
    /** Texto escrito pelo professor quando a decisão é "ajustada". */
    readonly textoProfessor: string | null;
    /** Explicação reescrita pelo professor (null ou ausente: vale a da IA). */
    readonly explicacaoProfessor?: string | null;
}

export interface Redacao {
    readonly id: string;
    /** Código do estudante. O nome nunca entra no sistema. */
    readonly aluno: string;
    readonly perfil: PerfilSociolinguistico;
    readonly titulo: string;
    readonly versao: number;
    /** Redação da qual esta é reescrita. */
    readonly origemId: string | null;
    readonly conteudo: string;
    readonly status: StatusRedacao;
    readonly apontamentos: readonly Apontamento[];
    readonly comentarioIa: string;
    readonly comentarioProfessor: string;
    readonly criadaEm: string;
    readonly enviadaEm: string | null;
    /** Motivo da última correção que falhou, para o professor tentar de novo. */
    readonly erroCorrecao?: string;
    /** Proposta de redação a que pertence; ausente ou null nas avulsas. */
    readonly propostaId?: string | null;
    /** Modalidade de correção (da proposta; avulsas usam a convencional). */
    readonly modalidade?: Modalidade;
    /** Notas por item: a IA sugere, o professor valida. Vazio antes da correção. */
    readonly notas?: readonly NotaItem[];
    /** Estimativa de linhas na folha de redação. */
    readonly linhas?: number;
}

export type Modalidade = 'enem' | 'convencional';

export const ROTULO_MODALIDADE: Readonly<Record<Modalidade, string>> = {
    enem: 'ENEM',
    convencional: 'Convencional',
};

/** Nota de uma competência do ENEM ou de um critério da correção convencional. */
export interface NotaItem {
    /** c1..c5 (ENEM) ou o critério convencional (gramatica, coesao...). */
    readonly chave: string;
    readonly titulo: string;
    /** Peso na média da correção convencional. */
    readonly peso: number;
    /** 200 (ENEM) ou 10 (convencional). */
    readonly notaMaxima: number;
    readonly notaIa: number;
    /** Por que a IA sugeriu a nota. Só para o professor: não vai ao aluno. */
    readonly justificativa: string;
    /** Erros e pontos a melhorar, segundo a IA. */
    readonly melhorar: string;
    /** Sugestão de melhoria para o aluno, segundo a IA. */
    readonly sugestao: string;
    /** Nota validada pelo professor; só ela chega ao aluno. */
    readonly notaProfessor: number | null;
    /** Versão do professor do "a melhorar" (null ou ausente: vale o da IA). */
    readonly melhorarProfessor?: string | null;
    /** Versão do professor da sugestão (null ou ausente: vale a da IA). */
    readonly sugestaoProfessor?: string | null;
}

/** O "a melhorar" que vai ao aluno: o do professor, se ele revisou. */
export function melhorarFinal(nota: NotaItem): string {
    return nota.melhorarProfessor ?? nota.melhorar;
}

/** A sugestão que vai ao aluno: a do professor, se ele revisou. */
export function sugestaoFinal(nota: NotaItem): string {
    return nota.sugestaoProfessor ?? nota.sugestao;
}

export interface ItemAvaliacao {
    readonly chave: string;
    readonly titulo: string;
    readonly descricao: string;
}

/** As cinco competências da matriz de referência do ENEM (mesma lista do back-end). */
export const COMPETENCIAS_ENEM: readonly ItemAvaliacao[] = [
    { chave: 'c1', titulo: 'Norma-padrão', descricao: 'Domínio da modalidade escrita formal da língua portuguesa.' },
    {
        chave: 'c2',
        titulo: 'Tema e tipo textual',
        descricao: 'Compreensão da proposta e desenvolvimento do tema no texto dissertativo-argumentativo.',
    },
    {
        chave: 'c3',
        titulo: 'Argumentação',
        descricao: 'Seleção, relação, organização e interpretação de informações em defesa de um ponto de vista.',
    },
    {
        chave: 'c4',
        titulo: 'Coesão',
        descricao: 'Conhecimento dos mecanismos linguísticos para a construção da argumentação.',
    },
    {
        chave: 'c5',
        titulo: 'Proposta de intervenção',
        descricao: 'Proposta de intervenção para o problema, respeitando os direitos humanos.',
    },
];

/** Critérios da correção convencional (mesma lista do back-end). */
export const CRITERIOS_CONVENCIONAIS: readonly ItemAvaliacao[] = [
    {
        chave: 'gramatica',
        titulo: 'Gramática e ortografia',
        descricao: 'Norma-padrão: ortografia, acentuação, concordância, regência e pontuação.',
    },
    {
        chave: 'coesao',
        titulo: 'Coesão textual',
        descricao: 'Ligação entre frases e parágrafos, com conectivos e retomadas.',
    },
    {
        chave: 'coerencia',
        titulo: 'Coerência',
        descricao: 'Ideias que fazem sentido juntas, sem contradições, fiéis ao tema.',
    },
    {
        chave: 'argumentacao',
        titulo: 'Argumentação',
        descricao: 'Ponto de vista claro, sustentado por argumentos, exemplos e dados.',
    },
    {
        chave: 'estrutura',
        titulo: 'Estrutura textual',
        descricao: 'Introdução, desenvolvimento e conclusão adequados ao gênero, em parágrafos.',
    },
    {
        chave: 'clareza',
        titulo: 'Clareza e organização',
        descricao: 'Frases claras e ideias numa ordem fácil de acompanhar.',
    },
];

export function descricaoItem(chave: string): string {
    return [...COMPETENCIAS_ENEM, ...CRITERIOS_CONVENCIONAIS].find((i) => i.chave === chave)?.descricao ?? '';
}

/** Notas aceitas no item: níveis oficiais do ENEM (0, 40, ..., 200) ou 0 a 10. */
export function niveisDe(notaMaxima: number): number[] {
    const passo = notaMaxima === 200 ? 40 : 1;

    return Array.from({ length: notaMaxima / passo + 1 }, (_, i) => i * passo);
}

export function modalidadeDasNotas(notas: readonly NotaItem[]): Modalidade {
    return notas[0]?.notaMaxima === 200 ? 'enem' : 'convencional';
}

export interface TotalNotas {
    readonly valor: number;
    /** 1000 (ENEM) ou 10 (convencional). */
    readonly maximo: number;
    /** Todas as notas usadas estão disponíveis (com `doProfessor`, todas validadas). */
    readonly completo: boolean;
}

/** Soma no ENEM (até 1000); média ponderada na convencional (0 a 10, uma casa). Igual ao back-end. */
export function totalNotas(notas: readonly NotaItem[], doProfessor = true): TotalNotas {
    const enem = modalidadeDasNotas(notas) === 'enem';
    let soma = 0;
    let pesos = 0;
    let completo = notas.length > 0;

    for (const n of notas) {
        const valor = doProfessor ? n.notaProfessor : n.notaIa;

        if (valor === null) {
            completo = false;
            continue;
        }

        const peso = enem ? 1 : Math.max(n.peso, 1);
        soma += valor * peso;
        pesos += peso;
    }

    if (enem) {
        return { valor: soma, maximo: 1000, completo };
    }

    return { valor: pesos ? Math.round((soma / pesos) * 10) / 10 : 0, maximo: 10, completo: completo && pesos > 0 };
}

/** "720" no ENEM; "7,5" na convencional. */
export function formatarNota(valor: number, maximo: number): string {
    return maximo <= 10 ? valor.toLocaleString('pt-BR', { maximumFractionDigits: 1 }) : String(Math.round(valor));
}

/** Notas que ainda esperam a validação do professor. */
export function notasPendentes(redacao: Redacao): number {
    return (redacao.notas ?? []).filter((n) => n.notaProfessor === null).length;
}

/** A folha de redação do ENEM tem 30 linhas; abaixo de 20 o texto fica curto. */
export const LINHAS_ENEM = { minimo: 20, maximo: 30 } as const;

/** Caracteres de uma linha da folha de redação (média de uma linha manuscrita). */
export const CARACTERES_POR_LINHA = 70;

export interface LinhaTexto {
    /** Posições no texto (índices de string): [inicio, fim). */
    readonly inicio: number;
    readonly fim: number;
}

/**
 * Quebra o texto nas linhas da folha de redação, como o back-end (`dominio.QuebrarLinhas`):
 * cada parágrafo começa numa linha nova, e as palavras vão para a linha seguinte quando
 * passam de 70 caracteres.
 */
export function quebrarLinhas(texto: string): LinhaTexto[] {
    const linhas: LinhaTexto[] = [];
    let base = 0;

    for (const paragrafo of texto.split('\n')) {
        let inicio = -1;
        let fim = 0;
        let tamanho = 0;

        for (const palavra of paragrafo.matchAll(/\S+/g)) {
            const ini = base + palavra.index;
            const n = [...palavra[0]].length;

            if (inicio >= 0 && tamanho + 1 + n > CARACTERES_POR_LINHA) {
                linhas.push({ inicio, fim });
                inicio = -1;
            }

            if (inicio < 0) {
                inicio = ini;
                tamanho = n;
            } else {
                tamanho += 1 + n;
            }

            fim = ini + palavra[0].length;
        }

        if (inicio >= 0) {
            linhas.push({ inicio, fim });
        }

        base += paragrafo.length + 1;
    }

    return linhas;
}

/** Linhas que o texto ocupa na folha de redação. */
export function contarLinhas(texto: string): number {
    return quebrarLinhas(texto).length;
}

/** Contador de linhas para quem escreve ou importa: "22 de 30 linhas", com alerta fora de 20 a 30 no ENEM. */
export function descreverLinhas(linhas: number, enem: boolean): { readonly texto: string; readonly alerta: boolean } {
    const plural = linhas === 1 ? 'linha' : 'linhas';

    if (!enem) {
        return { texto: `${linhas} ${plural} na folha de redação.`, alerta: false };
    }

    if (linhas > LINHAS_ENEM.maximo) {
        return {
            texto: `${linhas} linhas: passa ${linhas - LINHAS_ENEM.maximo} da folha do ENEM (${LINHAS_ENEM.maximo}); o que passar não é considerado.`,
            alerta: true,
        };
    }

    if (linhas < LINHAS_ENEM.minimo) {
        return {
            texto: `${linhas} de ${LINHAS_ENEM.maximo} ${plural}: o modelo ENEM pede no mínimo ${LINHAS_ENEM.minimo}.`,
            alerta: true,
        };
    }

    return { texto: `${linhas} de ${LINHAS_ENEM.maximo} linhas: dentro do modelo ENEM.`, alerta: false };
}

/** Aviso do limite de linhas do ENEM, ou null quando está dentro. */
export function avisoLinhas(linhas: number): string | null {
    if (linhas < LINHAS_ENEM.minimo) {
        return `O texto ocupa cerca de ${linhas} ${linhas === 1 ? 'linha' : 'linhas'}; o modelo ENEM pede no mínimo ${LINHAS_ENEM.minimo}.`;
    }

    if (linhas > LINHAS_ENEM.maximo) {
        return `O texto ocupa cerca de ${linhas} linhas; a folha do ENEM tem ${LINHAS_ENEM.maximo}, e o que passa não é considerado.`;
    }

    return null;
}

export interface NovaRedacao {
    readonly aluno: string;
    readonly perfil: PerfilSociolinguistico;
    readonly titulo: string;
    readonly origemId: string | null;
    /** Proposta de redação (opcional). */
    readonly propostaId?: string | null;
    readonly consentimentoFamilia: boolean;
    /** Arquivo PDF, TXT ou DOCX. Quando ausente, usa o texto colado. */
    readonly arquivo: File | null;
    readonly textoColado: string;
}

/** A explicação que vai ao aluno: a do professor, se ele reescreveu. */
export function explicacaoFinal(apontamento: Apontamento): string {
    return apontamento.explicacaoProfessor ?? apontamento.explicacao;
}

export function textoFinal(apontamento: Apontamento): string {
    if (apontamento.decisao === 'ajustada') {
        return apontamento.textoProfessor ?? apontamento.sugestaoIa;
    }

    return apontamento.sugestaoIa;
}

export function foiValidado(apontamento: Apontamento): boolean {
    return apontamento.decisao === 'aceita' || apontamento.decisao === 'ajustada';
}

export function contarPalavras(texto: string): number {
    return (texto.match(/[\p{L}\p{N}'-]+/gu) ?? []).length;
}
