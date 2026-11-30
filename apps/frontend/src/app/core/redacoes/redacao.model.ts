/** Critério de correção. Os ativos são definidos pelo admin (`/api/config`). */
export type Criterio = string;

/** Critérios da especificação da POC, usados quando a configuração não está disponível. */
export const CRITERIOS: readonly Criterio[] = ['Ortografia', 'Pontuação'];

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
}

export interface Redacao {
    readonly id: string;
    /** Código do estudante. O nome nunca entra no sistema. */
    readonly aluno: string;
    readonly turma: string;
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
    /** Texto fictício de demonstração. */
    readonly exemplo: boolean;
    /** Motivo da última correção que falhou, para o professor tentar de novo. */
    readonly erroCorrecao?: string;
    /** Proposta de redação a que pertence; ausente ou null nas avulsas. */
    readonly propostaId?: string | null;
    /** Quem enviou: o professor (importação) ou o próprio aluno (código de acesso). */
    readonly origem?: 'professor' | 'aluno';
    /** A proposta avalia as competências do ENEM. */
    readonly enem?: boolean;
    /** Notas por competência: a IA sugere, o professor valida. Vazio fora do ENEM ou antes da correção. */
    readonly notasEnem?: readonly NotaEnem[];
}

export interface NotaEnem {
    /** 1 a 5. */
    readonly competencia: number;
    readonly notaIa: number;
    /** Por que a IA sugeriu a nota (para o professor). */
    readonly justificativa: string;
    /** Nota validada pelo professor; só ela chega ao aluno. */
    readonly notaProfessor: number | null;
}

export interface Competencia {
    readonly numero: number;
    readonly titulo: string;
    readonly descricao: string;
}

/** As cinco competências da matriz de referência do ENEM (mesma lista do back-end). */
export const COMPETENCIAS_ENEM: readonly Competencia[] = [
    { numero: 1, titulo: 'Norma-padrão', descricao: 'Domínio da modalidade escrita formal da língua portuguesa.' },
    {
        numero: 2,
        titulo: 'Tema e tipo textual',
        descricao: 'Compreensão da proposta e desenvolvimento do tema no texto dissertativo-argumentativo.',
    },
    {
        numero: 3,
        titulo: 'Argumentação',
        descricao: 'Seleção, relação, organização e interpretação de informações em defesa de um ponto de vista.',
    },
    {
        numero: 4,
        titulo: 'Coesão',
        descricao: 'Conhecimento dos mecanismos linguísticos para a construção da argumentação.',
    },
    {
        numero: 5,
        titulo: 'Proposta de intervenção',
        descricao: 'Proposta de intervenção para o problema, respeitando os direitos humanos.',
    },
];

/** Níveis oficiais de cada competência. */
export const NIVEIS_ENEM: readonly number[] = [0, 40, 80, 120, 160, 200];

export function tituloCompetencia(numero: number): string {
    return COMPETENCIAS_ENEM.find((c) => c.numero === numero)?.titulo ?? `Competência ${numero}`;
}

/** Soma das notas (0 a 1000). Com `validadas`, usa só as notas do professor. */
export function totalEnem(notas: readonly NotaEnem[], validadas = true): number {
    return notas.reduce((soma, n) => soma + (validadas ? (n.notaProfessor ?? 0) : n.notaIa), 0);
}

/** Competências que ainda esperam a validação do professor. */
export function notasPendentes(redacao: Redacao): number {
    return (redacao.notasEnem ?? []).filter((n) => n.notaProfessor === null).length;
}

export interface NovaRedacao {
    readonly aluno: string;
    readonly turma: string;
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
