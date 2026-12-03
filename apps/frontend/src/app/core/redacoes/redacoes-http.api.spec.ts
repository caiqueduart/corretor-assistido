import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';

import { NovaRedacao } from './redacao.model';
import { RedacoesHttpApi } from './redacoes-http.api';
import { ApontamentoApi, TextoApi, deTextoApi } from './redacoes-http.mapeamento';

const APONTAMENTO: ApontamentoApi = {
    id: 'a1',
    criterio: 'Ortografia',
    trecho: 'ja',
    inicio: 3,
    fim: 5,
    sugestao: 'já',
    explicacao: 'Leva acento.',
    variacao: false,
    decisao: 'editada',
    sugestao_final: 'já agora',
};

const TEXTO: TextoApi = {
    id: 't1',
    aluno_codigo: '8A-07',
    grupo: 'Rural',
    titulo: 'Minha cidade',
    versao: 1,
    origem_id: null,
    conteudo: 'Eu ja fui.',
    status: 'revisao',
    comentario_ia: 'Bom texto.',
    comentario_professor: 'Bom texto.',
    erro_correcao: '',
    criado_em: '2026-11-20T10:00:00Z',
    enviado_em: null,
    apontamentos: [APONTAMENTO],
};

const NOVA: NovaRedacao = {
    aluno: ' Ipê Lilás ',
    perfil: 'Rural',
    titulo: '',
    origemId: null,
    consentimentoFamilia: true,
    arquivo: null,
    textoColado: 'Eu ja fui.',
};

describe('mapeamento da API de textos', () => {
    it('converte status, decisão e campos', () => {
        const r = deTextoApi(TEXTO);

        expect(r).toMatchObject({ aluno: '8A-07', perfil: 'Rural', status: 'em-revisao', erroCorrecao: undefined });
        expect(r.apontamentos[0]).toMatchObject({
            sugestaoIa: 'já',
            variacaoLinguistica: false,
            decisao: 'ajustada',
            textoProfessor: 'já agora',
        });
        expect(deTextoApi({ ...TEXTO, status: 'pendente' }).status).toBe('aguardando-ia');
        expect(deTextoApi({ ...TEXTO, status: 'concluido' }).status).toBe('devolvida');
        expect(deTextoApi({ ...TEXTO, apontamentos: undefined }).apontamentos).toEqual([]);
    });

    it('converte a modalidade, as linhas e as notas', () => {
        const r = deTextoApi({
            ...TEXTO,
            modalidade: 'enem',
            linhas: 22,
            notas: [
                {
                    chave: 'c1',
                    titulo: 'Norma-padrão',
                    peso: 1,
                    nota_maxima: 200,
                    nota_ia: 120,
                    justificativa: '3 desvios.',
                    melhorar: 'Acentos.',
                    sugestao: 'Releia.',
                    nota_professor: 160,
                },
            ],
        });

        expect(r).toMatchObject({ modalidade: 'enem', linhas: 22 });
        expect(r.notas?.[0]).toEqual({
            chave: 'c1',
            titulo: 'Norma-padrão',
            peso: 1,
            notaMaxima: 200,
            notaIa: 120,
            justificativa: '3 desvios.',
            melhorar: 'Acentos.',
            sugestao: 'Releia.',
            notaProfessor: 160,
            melhorarProfessor: null,
            sugestaoProfessor: null,
        });
        expect(deTextoApi(TEXTO)).toMatchObject({ modalidade: 'convencional', notas: [] });
    });
});

describe('RedacoesHttpApi', () => {
    let http: HttpTestingController;
    let api: RedacoesHttpApi;

    beforeEach(() => {
        TestBed.configureTestingModule({
            providers: [provideHttpClient(), provideHttpClientTesting(), RedacoesHttpApi],
        });
        http = TestBed.inject(HttpTestingController);
        api = TestBed.inject(RedacoesHttpApi);
    });

    afterEach(() => http.verify());

    it('lista com os apontamentos (completo=true)', async () => {
        const promessa = api.listar();
        http.expectOne('/api/textos?completo=true').flush({ textos: [TEXTO] });

        expect((await promessa)[0].apontamentos).toHaveLength(1);
    });

    it('importa texto colado em JSON, com o código do aluno como identificador', async () => {
        const promessa = api.importar(NOVA);
        const req = http.expectOne('/api/textos');
        expect(req.request.body).toMatchObject({ aluno_codigo: 'Ipê Lilás', grupo: 'Rural', consentimento: true });
        req.flush({ ...TEXTO, status: 'pendente', apontamentos: [] });

        expect((await promessa).status).toBe('aguardando-ia');
    });

    it('importa arquivo por multipart e mostra o erro de leitura', async () => {
        const arquivo = new File(['%PDF'], 'redacao.pdf', { type: 'application/pdf' });
        const promessa = api.importar({ ...NOVA, arquivo });
        const req = http.expectOne('/api/textos/importar');
        const corpo = req.request.body as FormData;
        expect(corpo.get('arquivos')).toBeInstanceOf(File);
        expect(corpo.get('consentimento')).toBe('true');
        req.flush({ criados: [], erros: [{ arquivo: 'redacao.pdf', mensagem: 'O PDF parece ser uma imagem.' }] });

        await expect(promessa).rejects.toThrow('O PDF parece ser uma imagem.');
    });

    it('pede a correção, acompanha até o fim e explica a falha', async () => {
        api.intervaloCorrecaoMs = 0;
        const promessa = api.corrigirComIa('t1');
        http.expectOne('/api/textos/t1/corrigir').flush(
            { ...TEXTO, status: 'corrigindo' },
            { status: 202, statusText: 'Accepted' },
        );
        await new Promise((fim) => setTimeout(fim, 5));
        http.expectOne('/api/textos/t1').flush({ ...TEXTO, status: 'corrigindo' });
        await new Promise((fim) => setTimeout(fim, 5));
        http.expectOne('/api/textos/t1').flush({
            ...TEXTO,
            status: 'pendente',
            erro_correcao: 'A IA está sobrecarregada.',
        });

        await expect(promessa).rejects.toThrow('A IA está sobrecarregada.');
    });

    it('devolve a correção pronta quando o texto sai de "corrigindo"', async () => {
        api.intervaloCorrecaoMs = 0;
        const promessa = api.corrigirComIa('t1');
        http.expectOne('/api/textos/t1/corrigir').flush(
            { ...TEXTO, status: 'corrigindo' },
            { status: 202, statusText: 'Accepted' },
        );
        await new Promise((fim) => setTimeout(fim, 5));
        http.expectOne('/api/textos/t1').flush(TEXTO);

        expect((await promessa).status).toBe('em-revisao');
    });

    it('se a correção já estava em andamento, só acompanha', async () => {
        api.intervaloCorrecaoMs = 0;
        const promessa = api.corrigirComIa('t1');
        http.expectOne('/api/textos/t1/corrigir').flush(
            { erro: { codigo: 'conflito', mensagem: 'A correção deste texto já está em andamento.' } },
            { status: 409, statusText: 'Conflict' },
        );
        await new Promise((fim) => setTimeout(fim, 5));
        http.expectOne('/api/textos/t1').flush({ ...TEXTO, status: 'corrigindo' });
        await new Promise((fim) => setTimeout(fim, 5));
        http.expectOne('/api/textos/t1').flush(TEXTO);

        expect((await promessa).status).toBe('em-revisao');
    });

    it('decide um apontamento ajustado como "editada" e devolve o texto atualizado', async () => {
        const promessa = api.decidir('t1', 'a1', 'ajustada', ' já agora ');
        const patch = http.expectOne('/api/textos/t1/apontamentos/a1');
        expect(patch.request.body).toEqual({ decisao: 'editada', sugestao_final: 'já agora' });
        patch.flush({ apontamento: APONTAMENTO, pendentes: 0 });
        await new Promise((fim) => setTimeout(fim)); // deixa o PATCH terminar e o GET partir
        http.expectOne('/api/textos/t1').flush(TEXTO);

        expect((await promessa).apontamentos[0].decisao).toBe('ajustada');
    });

    it('envia a explicação reescrita pelo professor junto com a decisão', async () => {
        const promessa = api.decidir('t1', 'a1', 'aceita', undefined, ' Minha explicação. ');
        const patch = http.expectOne('/api/textos/t1/apontamentos/a1');
        expect(patch.request.body).toEqual({ decisao: 'aceita', explicacao_final: 'Minha explicação.' });
        patch.flush({ apontamento: APONTAMENTO, pendentes: 0 });
        await new Promise((fim) => setTimeout(fim));
        http.expectOne('/api/textos/t1').flush(TEXTO);

        await promessa;
    });

    it('aceitar o restante só decide os pendentes', async () => {
        const promessa = api.decidirPendentes('t1', 'aceita');
        const req = http.expectOne('/api/textos/t1/decisoes');
        expect(req.request.body).toEqual({ decisao: 'aceita', apenas_pendentes: true });
        req.flush(TEXTO);

        await promessa;
    });

    it('valida as notas e devolve o texto atualizado', async () => {
        const promessa = api.validarNotas('t1', [{ chave: 'c1', nota: 80 }]);
        const put = http.expectOne('/api/textos/t1/notas');
        expect(put.request.method).toBe('PUT');
        expect(put.request.body).toEqual({ notas: [{ chave: 'c1', nota: 80 }] });
        put.flush({ notas: [] });
        await new Promise((fim) => setTimeout(fim));
        http.expectOne('/api/textos/t1').flush({
            ...TEXTO,
            notas: [
                {
                    ...{
                        chave: 'c1',
                        titulo: 'Norma-padrão',
                        peso: 1,
                        nota_maxima: 200,
                        nota_ia: 120,
                        justificativa: '3 desvios.',
                        melhorar: 'Acentos.',
                        sugestao: 'Releia.',
                        nota_professor: 160,
                    },
                    nota_professor: 80,
                },
            ],
        });

        expect((await promessa).notas?.[0].notaProfessor).toBe(80);
    });

    it('converte o erro da API em Error com a mensagem pronta', async () => {
        const promessa = api.enviarDevolutiva('t1');
        http.expectOne('/api/textos/t1/enviar').flush(
            { erro: { codigo: 'estado_invalido', mensagem: 'Ainda há apontamentos sem decisão.' } },
            { status: 409, statusText: 'Conflict' },
        );

        await expect(promessa).rejects.toThrow('Ainda há apontamentos sem decisão.');
    });
});
