import { linhasDaFolha } from './analise';
import {
    Apontamento,
    NotaItem,
    avisoLinhas,
    contarLinhas,
    descreverLinhas,
    formatarNota,
    niveisDe,
    quebrarLinhas,
    totalNotas,
} from './redacao.model';

const nota = (chave: string, notaMaxima: number, notaIa: number, notaProfessor: number | null, peso = 1): NotaItem => ({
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

describe('avaliação por modalidade', () => {
    it('soma no ENEM e faz a média ponderada na convencional, como o back-end', () => {
        const enem = [nota('c1', 200, 120, 160), nota('c2', 200, 80, null)];
        expect(totalNotas(enem, false)).toEqual({ valor: 200, maximo: 1000, completo: true });
        expect(totalNotas(enem)).toEqual({ valor: 160, maximo: 1000, completo: false });

        const conv = [nota('gramatica', 10, 9, 9, 2), nota('coesao', 10, 6, 6)];
        expect(totalNotas(conv)).toEqual({ valor: 8, maximo: 10, completo: true });
        expect(formatarNota(7.5, 10)).toBe('7,5');
        expect(formatarNota(720, 1000)).toBe('720');
    });

    it('oferece os níveis da escala', () => {
        expect(niveisDe(200)).toEqual([0, 40, 80, 120, 160, 200]);
        expect(niveisDe(10)).toHaveLength(11);
    });
});

describe('linhas da folha de redação', () => {
    // 20 palavras de 6 letras: 10 cabem numa linha de 70 caracteres (igual ao teste do back-end).
    const paragrafo = Array.from({ length: 20 }, () => 'abcdef').join(' ');

    it('quebra por palavra, com cada parágrafo numa linha nova', () => {
        expect(contarLinhas(paragrafo)).toBe(2);
        expect(contarLinhas(`${paragrafo}\n\n${paragrafo}\nCurto.`)).toBe(5);
        expect(contarLinhas('\n \n')).toBe(0);
        expect(quebrarLinhas('Olá mundo\nsegunda')).toEqual([
            { inicio: 0, fim: 9 },
            { inicio: 10, fim: 17 },
        ]);
    });

    it('avisa fora de 20 a 30 linhas no ENEM e só conta na convencional', () => {
        expect(avisoLinhas(12)).toContain('mínimo 20');
        expect(avisoLinhas(25)).toBeNull();
        expect(avisoLinhas(34)).toContain('30');
        expect(descreverLinhas(25, true)).toEqual({ texto: '25 de 30 linhas: dentro do modelo ENEM.', alerta: false });
        expect(descreverLinhas(33, true).alerta).toBe(true);
        expect(descreverLinhas(40, false)).toEqual({ texto: '40 linhas na folha de redação.', alerta: false });
    });

    it('numera as linhas e deixa o apontamento inteiro na linha em que começa', () => {
        const texto = 'Eu ja fui.\nOutra linha.';
        const apontamento = { id: 'a', inicio: 3, fim: 5, trecho: 'ja' } as Apontamento;
        const linhas = linhasDaFolha(texto, [apontamento]);

        expect(linhas.map((l) => l.numero)).toEqual([1, 2]);
        expect(linhas[0].trechos.map((t) => (t.tipo === 'texto' ? t.texto : `[${t.apontamento.trecho}]`))).toEqual([
            'Eu ',
            '[ja]',
            ' fui.',
        ]);
        expect(linhas[1].trechos).toEqual([{ tipo: 'texto', texto: 'Outra linha.' }]);
    });
});
