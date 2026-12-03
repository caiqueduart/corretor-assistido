import { textoCorrigido } from './analise';
import { REDACOES_EXEMPLO } from './mock/redacoes.exemplos';

describe('análise das redações', () => {
    const [v1] = REDACOES_EXEMPLO.filter((redacao) => redacao.aluno === '8A-03');

    it('aplica no texto só as correções validadas', () => {
        const corrigido = textoCorrigido(v1);

        expect(corrigido).toContain('Na semana passada, faltou');
        expect(corrigido).toContain('a gente jantou');
    });
});
