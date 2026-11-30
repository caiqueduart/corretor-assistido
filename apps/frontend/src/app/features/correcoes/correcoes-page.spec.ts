import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';

import { AuthService } from '../../core/auth/auth.service';
import { RedacoesMockApi } from '../../core/redacoes/mock/redacoes-mock.api';
import { NotaItem } from '../../core/redacoes/redacao.model';
import { RedacoesApi } from '../../core/redacoes/redacoes.api';
import { RedacoesService } from '../../core/redacoes/redacoes.service';
import { CorrecoesPage } from './correcoes-page';

const nota = (chave: string, notaIa: number, notaProfessor: number | null): NotaItem => ({
    chave,
    titulo: chave,
    peso: 1,
    notaMaxima: 200,
    notaIa,
    justificativa: '',
    melhorar: '',
    sugestao: '',
    notaProfessor,
});

describe('CorrecoesPage', () => {
    it('lista só as redações com notas, pendências primeiro, e filtra pela situação', async () => {
        TestBed.configureTestingModule({
            providers: [
                provideRouter([]),
                { provide: RedacoesApi, useClass: RedacoesMockApi },
                { provide: AuthService, useValue: { usuario: signal({ id: 'u1' }) } },
            ],
        });
        const api = TestBed.inject(RedacoesApi) as RedacoesMockApi;
        const servico = TestBed.inject(RedacoesService);
        await servico.carregar();
        const [validada, pendente] = servico.redacoes();
        const chaves = ['c1', 'c2', 'c3', 'c4', 'c5'];
        (api as unknown as { redacoes: unknown[] }).redacoes = servico
            .redacoes()
            .map((r) =>
                r.id === validada.id
                    ? { ...r, notas: chaves.map((c) => nota(c, 120, 160)) }
                    : r.id === pendente.id
                      ? { ...r, notas: chaves.map((c) => nota(c, 120, null)) }
                      : { ...r, notas: [] },
            );
        await servico.recarregar();

        const fixture = TestBed.createComponent(CorrecoesPage);
        fixture.detectChanges();
        const linhas = () => [...(fixture.nativeElement as HTMLElement).querySelectorAll('tbody tr')];

        expect(linhas()).toHaveLength(2);
        expect(linhas()[0].textContent).toContain('sugestão da IA');
        expect(linhas()[0].textContent).toContain('600');
        expect(linhas()[1].textContent).toContain('800');

        const abaValidar = [
            ...(fixture.nativeElement as HTMLElement).querySelectorAll<HTMLButtonElement>('[role=tab]'),
        ].find((b) => b.textContent?.includes('Notas a validar'))!;
        abaValidar.click();
        fixture.detectChanges();
        expect(linhas()).toHaveLength(1);
    });
});
