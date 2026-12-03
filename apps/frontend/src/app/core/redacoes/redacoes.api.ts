import { Decisao, NovaRedacao, Redacao } from './redacao.model';

export interface NotaValidada {
    /** c1..c5 (ENEM) ou o critério convencional. */
    readonly chave: string;
    readonly nota: number | null;
    /** Versão do professor do "a melhorar" (ausente: mantém o que havia; vazio: tira da devolutiva). */
    readonly melhorar?: string;
    /** Versão do professor da sugestão (ausente: mantém o que havia; vazio: tira da devolutiva). */
    readonly sugestao?: string;
}

/**
 * Contrato de acesso às redações. Em produção é atendido por `RedacoesHttpApi`
 * (back-end em Go); `RedacoesMockApi` fica para os testes.
 */
export abstract class RedacoesApi {
    abstract listar(): Promise<Redacao[]>;

    abstract importar(nova: NovaRedacao): Promise<Redacao>;

    /** Pede à IA a correção segundo os critérios ativos e espera o resultado. */
    abstract corrigirComIa(id: string): Promise<Redacao>;

    /** Espera terminar uma correção que já está em andamento (ex.: depois de recarregar a página). */
    abstract acompanharCorrecao(id: string): Promise<Redacao>;

    abstract decidir(
        id: string,
        apontamentoId: string,
        decisao: Decisao | null,
        textoProfessor?: string,
        /** Explicação reescrita pelo professor (ausente: vale a da IA). */
        explicacao?: string,
    ): Promise<Redacao>;

    /** Aplica a mesma decisão a todos os apontamentos ainda sem decisão. */
    abstract decidirPendentes(id: string, decisao: Exclude<Decisao, 'ajustada'>): Promise<Redacao>;

    abstract salvarComentario(id: string, comentario: string): Promise<Redacao>;

    /** Registra as notas do professor por item (null desfaz a validação). */
    abstract validarNotas(id: string, notas: readonly NotaValidada[]): Promise<Redacao>;

    /** Valida a revisão e libera a devolutiva ao estudante. */
    abstract enviarDevolutiva(id: string): Promise<Redacao>;
}
