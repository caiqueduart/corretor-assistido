import { Perfil } from '../../core/auth/auth.model';

/** Conta de teste do acesso rápido do login (só em desenvolvimento). */
export interface ContaDemo {
    readonly perfil: Perfil;
    /** Texto do botão (sem o e-mail). */
    readonly rotulo: string;
    readonly descricao: string;
    readonly email: string;
    readonly senha: string;
}
