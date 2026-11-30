import { ValidatorFn } from '@angular/forms';

/** Mesma regra do back-end (`dominio.NormalizarMatricula`). */
const FORMATO = /^[0-9A-Z][0-9A-Z./-]{2,18}[0-9A-Z]$/;

export const DICA_MATRICULA = 'De 4 a 20 letras e números, sem espaços. Nunca use o nome do aluno.';

export function normalizarMatricula(valor: string): string {
    return valor.trim().toUpperCase();
}

/** A matrícula identifica o aluno no sistema; precisa ter ao menos um número para um nome não passar por ela. */
export function matriculaValida(valor: string): boolean {
    const m = normalizarMatricula(valor);

    return FORMATO.test(m) && /\d/.test(m);
}

export const validarMatricula: ValidatorFn = (controle) =>
    !controle.value || matriculaValida(String(controle.value)) ? null : { matricula: true };

/** Lê várias matrículas (uma por linha, ou separadas por vírgula ou espaço), sem repetir. */
export function lerMatriculas(texto: string): { validas: string[]; invalidas: string[] } {
    const itens = [
        ...new Set(
            texto
                .split(/[\s,;]+/)
                .map(normalizarMatricula)
                .filter(Boolean),
        ),
    ];

    return { validas: itens.filter(matriculaValida), invalidas: itens.filter((m) => !matriculaValida(m)) };
}
