import { ChangeDetectionStrategy, Component, OnInit, computed, inject, input, output, signal } from '@angular/core';
import { NonNullableFormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';

import { ConfigService } from '../../core/admin/config.service';
import { Proposta, PropostasService } from '../../core/propostas/propostas.service';
import { Modalidade } from '../../core/redacoes/redacao.model';

/** Cria (proposta = null) ou edita uma proposta de redação. */
@Component({
    selector: 'app-proposta-formulario',
    imports: [ReactiveFormsModule],
    templateUrl: './proposta-formulario.html',
    styleUrl: './proposta-formulario.scss',
    changeDetection: ChangeDetectionStrategy.OnPush,
})
export class PropostaFormulario implements OnInit {
    private readonly propostas = inject(PropostasService);

    readonly proposta = input<Proposta | null>(null);
    readonly salvo = output<Proposta>();
    readonly cancelado = output<void>();

    protected readonly generos = this.propostas.generos;
    protected readonly nova = computed(() => this.proposta() === null);
    protected readonly salvando = signal(false);
    protected readonly erro = signal<string | null>(null);

    protected readonly formulario = inject(NonNullableFormBuilder).group({
        tema: ['', [Validators.required, Validators.minLength(3), Validators.maxLength(200)]],
        genero: ['Dissertativo-argumentativo', Validators.required],
        enunciado: ['', Validators.maxLength(4000)],
        prazo: [''],
        modalidade: [inject(ConfigService).modalidadePadrao() as Modalidade],
    });

    ngOnInit(): void {
        const atual = this.proposta();

        if (atual) {
            this.formulario.setValue({
                tema: atual.tema,
                genero: atual.genero,
                enunciado: atual.enunciado,
                prazo: atual.prazo ?? '',
                modalidade: atual.modalidade,
            });
        }
    }

    protected async salvar(): Promise<void> {
        this.formulario.markAllAsTouched();

        if (this.formulario.invalid || this.salvando()) {
            return;
        }

        const valores = this.formulario.getRawValue();
        const dados = {
            tema: valores.tema.trim(),
            genero: valores.genero,
            enunciado: valores.enunciado.trim(),
            prazo: valores.prazo || null,
            modalidade: valores.modalidade,
        };
        const atual = this.proposta();
        this.salvando.set(true);
        this.erro.set(null);

        try {
            this.salvo.emit(atual ? await this.propostas.alterar(atual.id, dados) : await this.propostas.criar(dados));
        } catch (erro) {
            this.erro.set(erro instanceof Error ? erro.message : 'Não foi possível salvar a proposta.');
        } finally {
            this.salvando.set(false);
        }
    }
}
