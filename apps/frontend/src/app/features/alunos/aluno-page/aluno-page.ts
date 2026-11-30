import { ChangeDetectionStrategy, Component, computed, inject, input } from '@angular/core';
import { RouterLink } from '@angular/router';

import { AlunosService } from '../../../core/redacoes/alunos.service';
import {
    ROTULO_MODALIDADE,
    Redacao,
    formatarNota,
    modalidadeDasNotas,
    totalNotas,
} from '../../../core/redacoes/redacao.model';
import { RedacoesService } from '../../../core/redacoes/redacoes.service';
import { Icone } from '../../../shared/icone/icone';
import { SituacaoVersao } from '../situacao-versao/situacao-versao';
import { Esqueleto } from '../../../shared/esqueleto/esqueleto';
import { ChamadaService } from '../../../core/alunos/chamada.service';

@Component({
    selector: 'app-aluno-page',
    imports: [RouterLink, Icone, SituacaoVersao, Esqueleto],
    templateUrl: './aluno-page.html',
    styleUrl: './aluno-page.scss',
    changeDetection: ChangeDetectionStrategy.OnPush,
})
export class AlunoPage {
    protected readonly chamada = inject(ChamadaService);
    protected readonly redacoes = inject(RedacoesService);
    private readonly alunos = inject(AlunosService);

    /** Vem do parâmetro `:codigo` da rota. */
    readonly codigo = input.required<string>();

    protected readonly aluno = computed(() => this.alunos.alunos().find((aluno) => aluno.codigo === this.codigo()));

    protected readonly rotuloModalidade = ROTULO_MODALIDADE;

    /** Histórico: todas as redações do aluno (de todas as propostas), da mais recente para a mais antiga. */
    protected readonly historico = computed(() =>
        this.redacoes
            .redacoes()
            .filter((r) => r.aluno === this.codigo())
            .sort((a, b) => b.criadaEm.localeCompare(a.criadaEm))
            .map((redacao) => ({ redacao, nota: this.nota(redacao) })),
    );

    private nota(redacao: Redacao): { texto: string; validada: boolean; modalidade: string } | null {
        const notas = redacao.notas ?? [];

        if (!notas.length) {
            return null;
        }

        const professor = totalNotas(notas);
        const usada = professor.completo ? professor : totalNotas(notas, false);

        return {
            texto: `${formatarNota(usada.valor, usada.maximo)}/${usada.maximo}`,
            validada: professor.completo,
            modalidade: ROTULO_MODALIDADE[modalidadeDasNotas(notas)],
        };
    }
}
