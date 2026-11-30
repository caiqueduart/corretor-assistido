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

    it('compara as notas do ENEM da IA e do professor só com as cinco competências validadas', async () => {
        const metricas = await montar(['Ortografia', 'Pontuação'], 15);
        expect(metricas.enem()).toBeNull();

        const api = TestBed.inject(RedacoesApi) as RedacoesMockApi;
        const servico = TestBed.inject(RedacoesService);
        const emRevisao = servico.redacoes().find((r) => r.status === 'em-revisao')!;
        const notas = [1, 2, 3, 4, 5].map((competencia) => ({
            competencia,
            notaIa: 120,
            justificativa: '',
            notaProfessor: competencia === 5 ? 80 : 120,
        }));
        (api as unknown as { redacoes: unknown[] }).redacoes = servico
            .redacoes()
            .map((r) => (r.id === emRevisao.id ? { ...r, enem: true, notasEnem: notas } : r));
        await servico.recarregar();

        expect(metricas.enem()).toMatchObject({
            redacoes: 1,
            mediaTotalIa: 600,
            mediaTotalProfessor: 560,
            concordancia: 80,
        });
        expect(metricas.enem()?.competencias[4]).toMatchObject({
            mediaIa: 120,
            mediaProfessor: 80,
            concordancia: 0,
            diferencaMedia: 40,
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
