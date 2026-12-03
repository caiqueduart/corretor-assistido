import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable, firstValueFrom } from 'rxjs';

import { mensagemDeErro } from '../api/erro-api';
import { Decisao, NovaRedacao, Redacao } from './redacao.model';
import { NotaValidada, RedacoesApi } from './redacoes.api';
import { TextoApi, decisaoParaApi, deTextoApi } from './redacoes-http.mapeamento';

interface RespostaImportacao {
    readonly criados: readonly TextoApi[];
    readonly erros: readonly { readonly arquivo: string; readonly mensagem: string }[];
}

const base = (id: string) => `/api/textos/${encodeURIComponent(id)}`;

/** Correção que passa disso provavelmente travou; o professor é avisado (ela pode terminar depois). */
const LIMITE_CORRECAO_MS = 5 * 60_000;
/** Falhas seguidas de rede toleradas enquanto acompanha a correção. */
const FALHAS_TOLERADAS = 5;

const esperar = (ms: number) => new Promise<void>((resolve) => setTimeout(resolve, ms));

/** `RedacoesApi` sobre o back-end em Go (`/api/textos`). */
@Injectable()
export class RedacoesHttpApi extends RedacoesApi {
    private readonly http = inject(HttpClient);

    /** Intervalo entre as consultas enquanto a IA corrige (os testes usam 0). */
    intervaloCorrecaoMs = 2000;

    async listar(): Promise<Redacao[]> {
        const resposta = await this.chamar(
            this.http.get<{ textos: TextoApi[] }>('/api/textos', { params: { completo: 'true' } }),
        );

        return resposta.textos.map(deTextoApi);
    }

    async importar(nova: NovaRedacao): Promise<Redacao> {
        const campos = {
            aluno_codigo: nova.aluno.trim(),
            grupo: nova.perfil,
            titulo: nova.titulo.trim(),
            origem_id: nova.origemId ?? '',
            proposta_id: nova.propostaId ?? '',
        };

        if (!nova.arquivo) {
            const texto = await this.chamar(
                this.http.post<TextoApi>('/api/textos', {
                    ...campos,
                    conteudo: nova.textoColado,
                    consentimento: nova.consentimentoFamilia,
                }),
            );

            return deTextoApi(texto);
        }

        // Com arquivo, o back-end extrai o texto de PDF, DOCX ou TXT.
        const formulario = new FormData();
        Object.entries(campos).forEach(([campo, valor]) => formulario.append(campo, valor));
        formulario.append('consentimento', String(nova.consentimentoFamilia));
        formulario.append('arquivos', nova.arquivo, nova.arquivo.name);

        const resposta = await this.chamar(this.http.post<RespostaImportacao>('/api/textos/importar', formulario));
        const criado = resposta.criados[0];

        if (!criado) {
            throw new Error(resposta.erros[0]?.mensagem ?? 'Não foi possível ler o arquivo.');
        }

        return deTextoApi(criado);
    }

    /**
     * Pede a correção à IA e acompanha até o fim. O back-end corrige em segundo plano
     * (responde 202 na hora); a tela consulta o texto até ele sair de "corrigindo".
     * Assim uma correção demorada (fila, limite do plano gratuito) não derruba a conexão.
     */
    async corrigirComIa(id: string): Promise<Redacao> {
        try {
            await this.chamar(this.http.post<TextoApi>(`${base(id)}/corrigir`, null));
        } catch (erro) {
            // Já em andamento (clique repetido, outra aba, resposta perdida): só acompanha.
            const atual = await this.obter(id).catch(() => null);

            if (atual?.status !== 'corrigindo') {
                throw erro;
            }
        }

        return this.acompanharCorrecao(id);
    }

    async acompanharCorrecao(id: string): Promise<Redacao> {
        const limite = Date.now() + LIMITE_CORRECAO_MS;
        let falhas = 0;

        for (;;) {
            await esperar(this.intervaloCorrecaoMs);

            let texto: Redacao;

            try {
                texto = await this.obter(id);
                falhas = 0;
            } catch (erro) {
                if (++falhas >= FALHAS_TOLERADAS) {
                    throw erro;
                }

                continue;
            }

            if (texto.status !== 'corrigindo') {
                // Se a correção falha, o back-end volta o texto para "pendente" e explica o motivo.
                if (texto.status === 'aguardando-ia' && texto.erroCorrecao) {
                    throw new Error(texto.erroCorrecao);
                }

                return texto;
            }

            if (Date.now() > limite) {
                throw new Error(
                    'A correção está demorando mais que o normal. Clique de novo daqui a pouco para ver o resultado.',
                );
            }
        }
    }

    async decidir(
        id: string,
        apontamentoId: string,
        decisao: Decisao | null,
        textoProfessor?: string,
        explicacao?: string,
    ): Promise<Redacao> {
        await this.chamar(
            this.http.patch(`${base(id)}/apontamentos/${encodeURIComponent(apontamentoId)}`, {
                decisao: decisaoParaApi(decisao),
                ...(decisao === 'ajustada' ? { sugestao_final: textoProfessor?.trim() ?? '' } : {}),
                ...(explicacao !== undefined && decisao && decisao !== 'recusada'
                    ? { explicacao_final: explicacao.trim() }
                    : {}),
            }),
        );

        return this.obter(id);
    }

    async decidirPendentes(id: string, decisao: Exclude<Decisao, 'ajustada'>): Promise<Redacao> {
        const texto = await this.chamar(
            this.http.post<TextoApi>(`${base(id)}/decisoes`, { decisao, apenas_pendentes: true }),
        );

        return deTextoApi(texto);
    }

    async salvarComentario(id: string, comentario: string): Promise<Redacao> {
        await this.chamar(this.http.put(`${base(id)}/comentario`, { comentario }));

        return this.obter(id);
    }

    async validarNotas(id: string, notas: readonly NotaValidada[]): Promise<Redacao> {
        await this.chamar(this.http.put(`${base(id)}/notas`, { notas }));

        return this.obter(id);
    }

    async enviarDevolutiva(id: string): Promise<Redacao> {
        return deTextoApi(await this.chamar(this.http.post<TextoApi>(`${base(id)}/enviar`, {})));
    }

    private async obter(id: string): Promise<Redacao> {
        return deTextoApi(await this.chamar(this.http.get<TextoApi>(base(id))));
    }

    /** As telas mostram `erro.message`; converte o erro HTTP na mensagem pronta do back-end. */
    private async chamar<T>(requisicao: Observable<T>): Promise<T> {
        try {
            return await firstValueFrom(requisicao);
        } catch (erro) {
            throw new Error(mensagemDeErro(erro));
        }
    }
}
