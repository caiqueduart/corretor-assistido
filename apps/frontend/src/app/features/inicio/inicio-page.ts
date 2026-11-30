import { DatePipe } from '@angular/common';
import { ChangeDetectionStrategy, Component, computed, inject } from '@angular/core';
import { RouterLink } from '@angular/router';

import { AuthService } from '../../core/auth/auth.service';
import { contarDecisoes } from '../../core/redacoes/analise';
import { formatarNota, modalidadeDasNotas, notasPendentes, totalNotas } from '../../core/redacoes/redacao.model';
import { RedacoesService } from '../../core/redacoes/redacoes.service';
import { Esqueleto } from '../../shared/esqueleto/esqueleto';
import { EstadoVazio } from '../../shared/estado-vazio/estado-vazio';
import { Icone, NomeIcone } from '../../shared/icone/icone';
import { saudacao, tempoRelativo } from '../../shared/tempo';
import { InicioAdmin } from './inicio-admin';
import { progressoDe, progressoPorProposta } from '../../core/propostas/progresso';
import { PropostasService, descreverPrazo } from '../../core/propostas/propostas.service';
import { tomPrazo } from '../propostas/propostas-page';

interface Indicador {
    readonly rotulo: string;
    readonly valor: number | string;
    readonly detalhe: string;
    readonly icone: NomeIcone;
    readonly link: string;
    readonly atencao?: boolean;
}

const SEMANA = 7 * 24 * 3_600_000;

/** Tela inicial: o que importa para cada perfil, logo depois do login. */
@Component({
    selector: 'app-inicio-page',
    imports: [RouterLink, DatePipe, Icone, Esqueleto, EstadoVazio, InicioAdmin],
    templateUrl: './inicio-page.html',
    styleUrl: './inicio-page.scss',
    changeDetection: ChangeDetectionStrategy.OnPush,
})
export class InicioPage {
    private readonly auth = inject(AuthService);
    protected readonly redacoes = inject(RedacoesService);

    protected readonly admin = computed(() => this.auth.temPerfil('admin'));
    protected readonly tempo = tempoRelativo;
    protected readonly propostas = inject(PropostasService);
    protected readonly descreverPrazo = descreverPrazo;
    protected readonly tomPrazo = tomPrazo;

    /** Abertas com o prazo mais próximo primeiro (sem prazo por último). */
    protected readonly emAndamento = computed(() => {
        const progresso = progressoPorProposta(this.redacoes.redacoes());

        return [...this.propostas.abertas()]
            .sort((a, b) => (a.prazo ?? '9999').localeCompare(b.prazo ?? '9999'))
            .slice(0, 4)
            .map((proposta) => {
                const p = progressoDe(progresso, proposta.id);

                return { proposta, progresso: p, porcentagem: p.total ? (100 * p.devolvidas) / p.total : 0 };
            });
    });

    protected readonly titulo = computed(() => `${saudacao()}, ${(this.auth.usuario()?.nome ?? '').split(/\s+/)[0]}`);

    protected readonly subtitulo = computed(() => {
        return this.admin()
            ? 'Visão geral do corretor, da equipe e da atividade recente.'
            : 'Veja as redações que esperam a sua revisão.';
    });

    protected readonly indicadores = computed<Indicador[]>(() => {
        const grupos = this.redacoes.porStatus();
        const desde = Date.now() - SEMANA;
        const naSemana = grupos.devolvidas.filter((r) => r.enviadaEm && Date.parse(r.enviadaEm) >= desde).length;
        const falhas = grupos.aguardandoIa.filter((r) => r.erroCorrecao).length;
        const aValidar = grupos.emRevisao.filter((r) => notasPendentes(r) > 0).length;
        const media = (modalidade: 'enem' | 'convencional') => {
            const valores = [...grupos.emRevisao, ...grupos.devolvidas]
                .map((r) => r.notas ?? [])
                .filter((notas) => notas.length && modalidadeDasNotas(notas) === modalidade)
                .map((notas) => totalNotas(notas))
                .filter((t) => t.completo)
                .map((t) => t.valor);

            return valores.length ? valores.reduce((s, v) => s + v, 0) / valores.length : null;
        };
        const enem = media('enem');
        const convencional = media('convencional');

        return [
            {
                rotulo: 'Para revisar',
                valor: grupos.emRevisao.length,
                detalhe: 'esperando a decisão do professor',
                icone: 'lapis',
                link: '/redacoes',
            },
            {
                rotulo: 'Notas a validar',
                valor: aValidar,
                detalhe: aValidar ? 'redações com notas da IA para conferir' : 'todas as notas conferidas',
                icone: 'selo',
                link: '/correcoes',
                atencao: aValidar > 0,
            },
            {
                rotulo: 'Média das notas',
                valor: enem === null ? '—' : formatarNota(Math.round(enem), 1000),
                detalhe:
                    'no modelo ENEM (de 1000)' +
                    (convencional === null
                        ? ''
                        : ` · convencional ${formatarNota(Math.round(convencional * 10) / 10, 10)}/10`),
                icone: 'metricas',
                link: '/correcoes',
            },
            {
                rotulo: 'Aguardando a IA',
                valor: grupos.aguardandoIa.length,
                detalhe: falhas ? `${falhas} com falha na correção` : 'ainda sem correção',
                icone: 'relogio',
                link: '/redacoes',
                atencao: falhas > 0,
            },
            {
                rotulo: 'Devolutivas na semana',
                valor: naSemana,
                detalhe: `${grupos.devolvidas.length} registradas no total`,
                icone: 'selo',
                link: '/redacoes',
            },
        ];
    });

    /** Revisões começadas primeiro, depois as mais antigas: é por onde o professor retoma. */
    protected readonly continuar = computed(() =>
        this.redacoes
            .porStatus()
            .emRevisao.map((redacao) => {
                const decisoes = contarDecisoes(redacao.apontamentos);
                const feitas = decisoes.total - decisoes.pendentes;

                return {
                    redacao,
                    feitas,
                    total: decisoes.total,
                    progresso: decisoes.total ? Math.round((100 * feitas) / decisoes.total) : 100,
                };
            })
            .sort(
                (a, b) =>
                    Number(b.feitas > 0) - Number(a.feitas > 0) || a.redacao.criadaEm.localeCompare(b.redacao.criadaEm),
            )
            .slice(0, 5),
    );

    protected readonly falhas = computed(() =>
        this.redacoes
            .porStatus()
            .aguardandoIa.filter((r) => r.erroCorrecao)
            .slice(0, 3),
    );

    protected readonly ultimasDevolutivas = computed(() =>
        [...this.redacoes.porStatus().devolvidas]
            .sort((a, b) => (b.enviadaEm ?? '').localeCompare(a.enviadaEm ?? ''))
            .slice(0, 5),
    );
}
