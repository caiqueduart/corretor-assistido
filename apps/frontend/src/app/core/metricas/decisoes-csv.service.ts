import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { firstValueFrom } from 'rxjs';

/** Colunas do CSV, na ordem do back-end. Sem conteúdo dos textos nem código do estudante. */
export const COLUNAS_DECISOES = [
    'texto_id',
    'versao',
    'grupo',
    'motor',
    'criterio',
    'variacao',
    'decisao',
    'decidido_em',
    'proposta_id',
] as const;

/** Nome do arquivo: decisoes-AAAA-MM-DD.csv */
export function nomeArquivoDecisoes(hoje = new Date()): string {
    const data = [hoje.getFullYear(), hoje.getMonth() + 1, hoje.getDate()]
        .map((n) => String(n).padStart(2, '0'))
        .join('-');

    return `decisoes-${data}.csv`;
}

@Injectable({ providedIn: 'root' })
export class DecisoesCsvService {
    private readonly http = inject(HttpClient);

    /**
     * Baixa o CSV com uma linha por decisão do professor. A rota exige o token no
     * cabeçalho, por isso o arquivo vem pelo HttpClient e não por um link direto.
     */
    async baixar(proposta = ''): Promise<void> {
        let params = new HttpParams();

        if (proposta) {
            params = params.set('proposta', proposta);
        }

        const arquivo = await firstValueFrom(
            this.http.get('/api/metricas/decisoes.csv', { params, responseType: 'blob' }),
        );

        salvarArquivo(arquivo, nomeArquivoDecisoes());
    }
}

function salvarArquivo(conteudo: Blob, nome: string): void {
    const url = URL.createObjectURL(conteudo);
    const link = document.createElement('a');
    link.href = url;
    link.download = nome;
    link.style.display = 'none';
    document.body.append(link);
    link.click();
    link.remove();
    setTimeout(() => URL.revokeObjectURL(url), 0);
}
