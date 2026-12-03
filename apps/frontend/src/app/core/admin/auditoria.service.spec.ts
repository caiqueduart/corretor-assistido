import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';

import { AuditoriaService, autorDe, descreverAlvo, descreverDetalhe, rotuloAcao } from './auditoria.service';

describe('AuditoriaService', () => {
    it('busca com o limite e converte os registros', async () => {
        TestBed.configureTestingModule({ providers: [provideHttpClient(), provideHttpClientTesting()] });
        const http = TestBed.inject(HttpTestingController);

        const promessa = TestBed.inject(AuditoriaService).listar(500);
        http.expectOne('/api/auditoria?limite=500').flush({
            registros: [
                {
                    id: 7,
                    usuario_id: 'u1',
                    acao: 'login',
                    entidade: 'usuario',
                    entidade_id: 'u1',
                    detalhe: '',
                    criado_em: '2026-11-20T12:00:00Z',
                },
            ],
        });

        expect(await promessa).toEqual([
            {
                id: 7,
                usuarioId: 'u1',
                acao: 'login',
                entidade: 'usuario',
                entidadeId: 'u1',
                detalhe: '',
                criadoEm: '2026-11-20T12:00:00Z',
            },
        ]);
        http.verify();
    });
});

describe('descrição dos registros', () => {
    it('mostra o nome do autor ou "Sistema"', () => {
        expect(autorDe({ usuarioId: null }, new Map())).toBe('Sistema');
        expect(autorDe({ usuarioId: 'u1' }, new Map([['u1', 'Ana']]))).toBe('Ana');
        expect(autorDe({ usuarioId: 'u9' }, new Map())).toBe('Usuário removido');
    });

    it('traduz as ações conhecidas e mantém as desconhecidas legíveis', () => {
        expect(rotuloAcao('enviar_devolutiva')).toBe('Registrou devolutiva');
        expect(rotuloAcao('acao_nova')).toBe('Acao nova');
    });

    it.each([
        ['criar_texto', 'versao=2 origem=docx', 'versão 2 · arquivo DOCX'],
        ['criar_texto', 'versao=1 origem=colado', 'versão 1 · texto colado'],
        ['decidir_todos', 'decisao=recusada apontamentos=1', 'Recusou 1 apontamento'],
        [
            'corrigir',
            'motor=ia modelo=gemini-3.5-flash apontamentos=1 descartados=0 duracao=0s',
            'IA (gemini-3.5-flash) · 1 apontamento',
        ],
        ['decidir_todos', 'decisao=aceita apontamentos=3 pendentes=true', 'Aceitou 3 apontamentos pendentes'],
        [
            'alterar_config',
            'criterios=Ortografia,Pontuação limiar=15',
            'critérios: Ortografia, Pontuação · limiar 15 p.p.',
        ],
        ['criar_usuario', 'perfil=professor', 'perfil Professor'],
        [
            'alterar_usuario',
            'nome perfil=admin ativo=false senha',
            'nome alterado · perfil Administrador · acesso desativado · senha redefinida',
        ],
        ['excluir_texto', '', ''],
    ])('%s "%s" → "%s"', (acao, detalhe, esperado) => {
        expect(descreverDetalhe({ acao, detalhe })).toBe(esperado);
    });

    it('mostra o nome do usuário afetado', () => {
        const nomes = new Map([['u2', 'Bruno']]);
        const base = { usuarioId: 'u1', entidade: 'usuario' };

        expect(descreverAlvo({ ...base, acao: 'alterar_usuario', entidadeId: 'u2' }, nomes)).toBe('Bruno');
        expect(descreverAlvo({ ...base, acao: 'login', entidadeId: 'u1' }, nomes)).toBe('');
        expect(
            descreverAlvo({ ...base, acao: 'excluir_texto', entidade: 'texto', entidadeId: 't-123456789' }, nomes),
        ).toBe('texto t-123456');
    });
});
