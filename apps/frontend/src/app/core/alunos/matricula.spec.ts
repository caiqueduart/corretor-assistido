import { matriculaValida, normalizarMatricula } from './matricula';

describe('matrícula', () => {
    it('aceita matrículas e recusa nomes', () => {
        expect(matriculaValida(' 2026080012 ')).toBe(true);
        expect(matriculaValida('ab-2026/3')).toBe(true);
        expect(normalizarMatricula(' ab-2026/3 ')).toBe('AB-2026/3');
        for (const invalida of ['', '123', 'Ana Souza', 'ANASOUZA', '2026 0812', '-2026', '2026#1']) {
            expect(matriculaValida(invalida)).toBe(false);
        }
    });
});
