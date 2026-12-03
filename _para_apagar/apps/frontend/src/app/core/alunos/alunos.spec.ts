import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';

import { AuthService } from '../auth/auth.service';
import { ChamadaService } from './chamada.service';
import { lerMatriculas, matriculaValida, normalizarMatricula } from './matricula';

describe('matrícula', () => {
    it('aceita matrículas e recusa nomes', () => {
        expect(matriculaValida(' 2026080012 ')).toBe(true);
        expect(matriculaValida('ab-2026/3')).toBe(true);
        expect(normalizarMatricula(' ab-2026/3 ')).toBe('AB-2026/3');
        for (const invalida of ['', '123', 'Ana Souza', 'ANASOUZA', '2026 0812', '-2026', '2026#1']) {
            expect(matriculaValida(invalida)).toBe(false);
        }
    });

    it('lê várias matrículas sem repetir e separa as inválidas', () => {
        expect(lerMatriculas('2026001\n2026002, 2026001;Maria')).toEqual({
            validas: ['2026001', '2026002'],
            invalidas: ['MARIA'],
        });
    });
});

describe('ChamadaService', () => {
    const usuario = signal<{ id: string } | null>({ id: 'u1' });

    beforeEach(() => {
        localStorage.clear();
        usuario.set({ id: 'u1' });
        TestBed.configureTestingModule({ providers: [{ provide: AuthService, useValue: { usuario } }] });
    });

    it('guarda o nome só no navegador, separado por usuário', () => {
        const chamada = TestBed.inject(ChamadaService);
        TestBed.tick();

        chamada.definir('2026080001', ' Maria Souza ');

        expect(chamada.rotulo('2026080001')).toBe('Maria Souza (2026080001)');
        expect(chamada.rotulo('2026080002')).toBe('2026080002');
        expect(JSON.parse(localStorage.getItem('corretor.chamada.u1')!)).toEqual({ '2026080001': 'Maria Souza' });

        usuario.set({ id: 'u2' });
        TestBed.tick();
        expect(chamada.nome('2026080001')).toBeNull();
    });

    it('exporta e importa a cópia, e recusa arquivo estranho', () => {
        const chamada = TestBed.inject(ChamadaService);
        TestBed.tick();
        chamada.definir('2026080001', 'Maria');
        const copia = chamada.exportar();

        chamada.esquecer();
        expect(chamada.total()).toBe(0);

        expect(chamada.importar(copia)).toBe(1);
        expect(chamada.nome('2026080001')).toBe('Maria');
        expect(() => chamada.importar('{"outro":1}')).toThrow('não é uma lista de chamada');
    });
});
