import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';

import { ConfigService } from '../admin/config.service';
import { MetricasService } from './metricas.service';
import { RedacoesMockApi } from './mock/redacoes-mock.api';
import { RedacoesApi } from './redacoes.api';
import { RedacoesService } from './redacoes.service';

async function montar(criterios: string[], limiar: number) {
    TestBed.configureTestingModule({
        providers: [
            { provide: RedacoesApi, useClass: RedacoesMockApi },
            {
                provide: ConfigService,
                useValue: { criterios: signal(criterios), limiarVies: signal(limiar), grupos: signal([]) },
            },
        ],
    });
    await TestBed.inject(RedacoesService).carregar();

    return TestBed.inject(MetricasService);
}

describe('MetricasService com a configuração do admin', () => {
    it('usa o limiar de viés configurado', async () => {
        const rigoroso = (await montar(['Ortografia', 'Pontuação'], 5)).porPerfil().filter((l) => l.alerta).length;
        TestBed.resetTestingModule();
        const frouxo = (await montar(['Ortografia', 'Pontuação'], 50)).porPerfil().filter((l) => l.alerta).length;

        expect(rigoroso).toBeGreaterThan(0);
        expect(frouxo).toBe(0);
    });

    it('o filtro de proposta restringe as redações consideradas', async () => {
        const metricas = await montar(['Ortografia', 'Pontuação'], 15);
        const total = metricas.devolutivas().total;

        metricas.proposta.set('proposta-inexistente');
        expect(metricas.devolutivas().total).toBe(0);
        expect(metricas.decisoesRegistradas()).toBe(0);

        metricas.proposta.set('');
        expect(metricas.devolutivas().total).toBe(total);
    });

    it('compara as notas da IA e do professor por modalidade, só com todas as notas validadas', async () => {
        const metricas = await montar(['Ortografia', 'Pontuação'], 15);
        expect(metricas.avaliacoes()).toEqual([]);

        const api = TestBed.inject(RedacoesApi) as RedacoesMockApi;
        const servico = TestBed.inject(RedacoesService);
        const [primeira, segunda] = servico
            .redacoes()
            .filter((r) => r.status === 'em-revisao' || r.status === 'devolvida');
        const nota = (chave: string, notaMaxima: number, notaIa: number, notaProfessor: number | null, peso = 1) => ({
            chave,
            titulo: chave,
            peso,
            notaMaxima,
            notaIa,
            justificativa: '',
            melhorar: '',
            sugestao: '',
            notaProfessor,
        });
        const enem = ['c1', 'c2', 'c3', 'c4', 'c5'].map((c) => nota(c, 200, 120, c === 'c5' ? 80 : 120));
        const convencional = [nota('gramatica', 10, 8, 6, 2), nota('coesao', 10, 5, 5)];
        (api as unknown as { redacoes: unknown[] }).redacoes = servico
            .redacoes()
            .map((r) =>
                r.id === primeira.id
                    ? { ...r, modalidade: 'enem', notas: enem }
                    : r.id === segunda.id
                      ? { ...r, modalidade: 'convencional', notas: convencional }
                      : r,
            );
        await servico.recarregar();

        const [e, c] = metricas.avaliacoes();
        expect(e).toMatchObject({
            modalidade: 'enem',
            redacoes: 1,
            notaMaxima: 1000,
            mediaIa: 600,
            mediaProfessor: 560,
            concordancia: 80,
        });
        expect(e.itens[4]).toMatchObject({ mediaIa: 120, mediaProfessor: 80, concordancia: 0, diferencaMedia: 40 });
        // Média ponderada: IA (8·2 + 5) / 3 = 7; professor (6·2 + 5) / 3 = 5,7.
        expect(c).toMatchObject({
            modalidade: 'convencional',
            notaMaxima: 10,
            mediaIa: 7,
            mediaProfessor: 5.7,
            concordancia: 50,
        });
    });

    it('lista os critérios ativos e mantém os que já aparecem nas correções', async () => {
        const metricas = await montar(['Concordância'], 15);
        const criterios = metricas.porCriterio().map((l) => l.criterio);

        expect(criterios[0]).toBe('Concordância');
        expect(criterios).toEqual(expect.arrayContaining(['Ortografia', 'Pontuação']));
        expect(metricas.limiar()).toBe(15);
    });
});
