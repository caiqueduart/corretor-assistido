import { TestBed } from '@angular/core/testing';

import { NotaItem } from '../../../core/redacoes/redacao.model';
import { NotaValidada } from '../../../core/redacoes/redacoes.api';
import { NotasAvaliacao } from './notas-avaliacao';

const nota: NotaItem = {
    chave: 'gramatica',
    titulo: 'Gramática e ortografia',
    peso: 1,
    notaMaxima: 10,
    notaIa: 9,
    justificativa: 'Poucos desvios.',
    melhorar: 'Acentos.',
    sugestao: 'Releia o texto.',
    notaProfessor: 8,
    sugestaoProfessor: 'Revise os acentos de público e têm.',
};

describe('NotasAvaliacao', () => {
    it('mostra a justificativa só para leitura e salva os textos revisados pelo professor', () => {
        const fixture = TestBed.createComponent(NotasAvaliacao);
        fixture.componentRef.setInput('notas', [nota]);
        const emitidos: NotaValidada[][] = [];
        fixture.componentInstance.validar.subscribe((v) => emitidos.push(v));
        fixture.detectChanges();
        const el = fixture.nativeElement as HTMLElement;

        expect(el.querySelector('summary')?.textContent).toContain('Detalhes da nota');
        expect(el.querySelector('.avaliacao__justificativa')?.textContent).toContain('Poucos desvios.');
        const [melhorar, sugestao] = [...el.querySelectorAll('textarea')];
        expect(melhorar.value).toBe('Acentos.');
        expect(sugestao.value).toBe('Revise os acentos de público e têm.');

        // Sem mudança, não salva nada.
        sugestao.dispatchEvent(new Event('change'));
        expect(emitidos).toEqual([]);

        // Apagar o "a melhorar" salva vazio e mantém a nota escolhida.
        melhorar.value = '';
        melhorar.dispatchEvent(new Event('change'));
        expect(emitidos).toEqual([[{ chave: 'gramatica', nota: 8, melhorar: '' }]]);
    });

    it('com a devolutiva registrada, mostra os textos finais sem campos de edição', () => {
        const fixture = TestBed.createComponent(NotasAvaliacao);
        fixture.componentRef.setInput('notas', [{ ...nota, melhorarProfessor: '' }]);
        fixture.componentRef.setInput('bloqueado', true);
        fixture.detectChanges();
        const el = fixture.nativeElement as HTMLElement;

        expect(el.querySelector('textarea')).toBeNull();
        expect(el.textContent).not.toContain('Acentos.');
        expect(el.textContent).toContain('Revise os acentos de público e têm.');
    });
});
