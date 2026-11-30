import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';

import { AuthService } from '../../../core/auth/auth.service';
import { RedacoesMockApi } from '../../../core/redacoes/mock/redacoes-mock.api';
import { RedacoesApi } from '../../../core/redacoes/redacoes.api';
import { RedacoesService } from '../../../core/redacoes/redacoes.service';
import { RevisaoPage } from './revisao-page';

describe('RevisaoPage: área de trabalho da correção', () => {
    it('mostra o texto, as etapas e o que falta, e só libera o registro quando tudo está decidido', async () => {
        TestBed.configureTestingModule({
            providers: [
                provideRouter([]),
                { provide: RedacoesApi, useClass: RedacoesMockApi },
                { provide: AuthService, useValue: { usuario: signal({ id: 'u1' }) } },
            ],
        });
        const servico = TestBed.inject(RedacoesService);
        await servico.carregar();
        const redacao = servico
            .redacoes()
            .find((r) => r.status === 'em-revisao' && r.apontamentos.some((a) => !a.decisao))!;

        const fixture = TestBed.createComponent(RevisaoPage);
        fixture.componentRef.setInput('id', redacao.id);
        fixture.detectChanges();
        const el = fixture.nativeElement as HTMLElement;

        expect(el.querySelector('.trabalho__folha .folha')).not.toBeNull();
        const etapas = [...el.querySelectorAll<HTMLButtonElement>('.etapas__aba')];
        expect(etapas.map((e) => e.textContent?.replace(/\s+/g, ' ').trim())).toEqual([
            expect.stringContaining('Correções'),
            expect.stringContaining('Notas'),
            expect.stringContaining('Recado'),
        ]);
        expect(el.querySelector('.trabalho__progresso')?.textContent).toContain('Faltam');
        const registrar = [...el.querySelectorAll<HTMLButtonElement>('.trabalho__rodape button')].find((b) =>
            b.textContent?.includes('Registrar'),
        )!;
        expect(registrar.disabled).toBe(true);

        // A etapa Recado traz o campo do recado; a prévia troca a área de trabalho pela devolutiva.
        etapas[2].click();
        fixture.detectChanges();
        expect(el.querySelector('#campo-recado')).not.toBeNull();

        [...el.querySelectorAll<HTMLButtonElement>('.trabalho__rodape button')]
            .find((b) => b.textContent?.includes('Prévia'))!
            .click();
        fixture.detectChanges();
        expect(el.querySelector('.trabalho')).toBeNull();
        expect(el.querySelector('app-devolutiva')).not.toBeNull();
    });
});
