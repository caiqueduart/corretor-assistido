import { NotaItem, avisoLinhas, contarLinhas, formatarNota, niveisDe, totalNotas } from './redacao.model';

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

    it('estima as linhas da folha e avisa fora de 20 a 30', () => {
        const paragrafo = 'a'.repeat(140);
        expect(contarLinhas(`${paragrafo}\n\n${paragrafo}\nCurto.`)).toBe(5);
        expect(avisoLinhas(12)).toContain('mínimo 20');
        expect(avisoLinhas(25)).toBeNull();
        expect(avisoLinhas(34)).toContain('30');
    });
});
