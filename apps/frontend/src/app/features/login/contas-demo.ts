import { ContaDemo } from './conta-demo';

/**
 * Contas da base de demonstração (`go run ./cmd/demo -recriar`), para o "Acesso rápido" do login.
 * Só aparecem em modo de desenvolvimento (`ng serve`); o build de produção não mostra o bloco.
 */
export const CONTAS_DEMO: readonly ContaDemo[] = [
    {
        perfil: 'admin',
        rotulo: 'Administrador',
        descricao: 'Usuários, configurações, auditoria e métricas.',
        email: 'admin@escola.exemplo',
        senha: 'senha-de-teste-123',
    },
    {
        perfil: 'professor',
        rotulo: 'Professora · 8º ano',
        descricao: 'Paula: propostas, correções e devolutivas do 8º ano.',
        email: 'professor@escola.exemplo',
        senha: 'senha-professor-1',
    },
    {
        perfil: 'professor',
        rotulo: 'Professor · 9º ano',
        descricao: 'João: propostas do 9º ano, com as redações no modelo ENEM.',
        email: 'joao@escola.exemplo',
        senha: 'senha-professor-2',
    },
];
