# Leitura de código e dívida técnica (passo 2)

Versão analisada: tag `1.0.0` (antes de qualquer refatoração).

## 1. Ponto escolhido e por quê

**Fluxo de correção de uma redação**, do clique em "Corrigir com IA" até a devolutiva ao aluno.

É o ponto mais crucial do sistema: é a razão de existir do produto, concentra a chamada à IA (lenta, cara e sujeita a falhas), grava no banco em várias etapas e alimenta as métricas de observabilidade (Golden Signals). Um defeito aqui afeta professor, aluno e o painel do Grafana.

Arquivos lidos:

| Camada | Arquivo | Linhas |
|---|---|---|
| API | `apps/backend/internal/api/textos.go` | 700 |
| API | `apps/backend/internal/api/servidor.go` | 356 |
| Persistência | `apps/backend/internal/store/textos.go` | 523 |
| Autenticação | `apps/backend/internal/auth/auth.go` (limitador de login) | 150 |
| Interface | `apps/frontend/src/app/features/revisao/revisao-page/revisao-page.ts` | 322 |

## 2. Técnica aplicada

**Leitura baseada em cenário (walkthrough do fluxo) combinada com checklist.**

1. *Cenário:* seguir o caso de uso "professor corrige e envia a devolutiva" de ponta a ponta, na ordem em que o código executa (`rotas()` → `corrigir` → `IniciarCorrecao` → `agendarCorrecao` → `SalvarCorrecao` → `decidir` → `Enviar` → `devolutiva`), perguntando em cada passo "o que acontece se isto falhar aqui?".
2. *Checklist:* em cada função, verificar tamanho, aninhamento, duplicação, números e textos fixos, erros ignorados, regra de negócio na camada errada, tratamento de falha parcial e consultas ao banco.

Cada achado abaixo cita o arquivo e a linha na versão `1.0.0`, para o grupo poder conferir.

## 3. Achados

Gravidade: **Alta** (comportamento errado ou risco real), **Média** (dificulta manter ou escalar), **Baixa** (limpeza).

### 3.1 Defeitos de comportamento

| # | Gravidade | Onde | Achado |
|---|---|---|---|
| D1 | Alta | `api/textos.go:340-354` | **Texto fica preso em "corrigindo".** `IniciarCorrecao` já marcou o texto como `corrigindo`; se em seguida `BuscarProposta` falhar, a função responde 500 e retorna sem chamar `FalharCorrecao`. O texto só é liberado se o servidor reiniciar (`ResetarCorrecoesInterrompidas`), e até lá o professor recebe "correção já em andamento". |
| D2 | Média | `api/textos.go:430` e `:434-446` | **Métrica de sucesso incorreta.** `s.obs.Correcao(modelo, true, ...)` é registrada antes de `SalvarCorrecao`. Se a gravação falhar, a correção conta como sucesso no Prometheus e como falha para o professor. O painel do Grafana mostra uma taxa de sucesso maior do que a real. |
| D3 | Média | `api/servidor.go:314-330`, `auth/auth.go:102-150` | **Bloqueio de login por e-mail permite negar acesso a terceiros.** A chave do limitador é só o e-mail: quem digitar 5 senhas erradas para o e-mail de um professor o bloqueia por 15 minutos. Além disso, `Falhou` cria uma entrada para qualquer e-mail, existente ou não, e a entrada só é removida quando a mesma chave é consultada de novo; e-mails aleatórios fazem o mapa crescer sem limite. |
| D4 | Baixa | `api/servidor.go:203` e `:233` | **Código morto.** `chaveCtx` grava o usuário no contexto, mas nada o lê (o usuário já é passado como argumento ao manipulador). |

### 3.2 Code smells

| # | Gravidade | Onde | Smell | Refatoração sugerida |
|---|---|---|---|---|
| S1 | Alta | `api/textos.go:377-454` (`agendarCorrecao`) | **Método longo** (78 linhas), com closures aninhadas (`bg`, `falhar`, `defer` de `recover`) e várias responsabilidades: fila de concorrência, timeout, duas chamadas à IA, métricas, gravação, log e auditoria. As duas ramificações de erro (linhas 413-417 e 424-428) repetem o mesmo trio métrica + log + `falhar`. `dur` é calculado duas vezes. | Extract Method (`executarCorrecao`, `registrarFalha`), Replace Nested Conditional with Guard Clauses |
| S2 | Média | `api/textos.go` (700 linhas) | **Classe grande / mudança divergente.** Um arquivo reúne validação, upload, listagem, orquestração da IA, revisão, notas e montagem da devolutiva. Mudar a devolutiva exige abrir o mesmo arquivo que a importação. | Extract Class / Move Method para `criacao.go`, `correcao.go`, `revisao.go`, `devolutiva.go` |
| S3 | Média | `api/textos.go:51-132` (`preparar`) | **Complexidade alta**: cerca de 20 ramificações em 80 linhas, misturando validação de campos, consultas ao banco (origem e proposta) e regras de reescrita. | Decompose Conditional / Extract Method (`resolverOrigem`, `resolverProposta`, `validarCampos`) |
| S4 | Média | `api/textos.go:458-519` (`decidir`) | **Regra de negócio na camada HTTP.** "Editar para o mesmo texto da sugestão equivale a aceitar" (linhas 499-503) é regra de domínio, mas vive no manipulador. Há aninhamento de 4 níveis e duas buscas do mesmo texto (linhas 489 e 513). | Move Method para `dominio`/`store`, Guard Clauses |
| S5 | Média | `api/textos.go:485`, `:555`, `:575` | **Código duplicado.** O bloco `if e := excede(...); e != nil { falha(w, 422, ...); return }` aparece três vezes; o padrão "grava e depois `BuscarTexto` + `falhaStore` + `escrever`" se repete em `obterTexto`, `decidirTodos`, `enviar` e `devolutiva`. | Extract Method (`responderTexto`, `validarTamanho`) |
| S6 | Média | `store/textos.go:414-445`, `:449-472`, `:474-487`, `:490-523` | **Código duplicado na persistência.** `Decidir`, `DecidirTodos`, `AtualizarComentario` e `Enviar` repetem `BeginTx` + `defer Rollback` + `exigirRevisao` + `Commit`. | Extract Method / Template Method (`emRevisao(ctx, id, func(tx))`) |
| S7 | Baixa | `api/textos.go:120` e `:113`, `:485`, `:555`, `:575` | **Números mágicos**: 40, 120, 500, 2000 (limites de campos), sendo 120 e 2000 repetidos. Só `maxArquivos` virou constante. | Replace Magic Number with Symbolic Constant |
| S8 | Baixa | `store/textos.go:314`, `:362`, `:373`, `:381` | **Textos fixos duplicando constantes.** Os status `'corrigindo'`, `'revisao'`, `'pendente'` aparecem como strings dentro do SQL, embora existam `dominio.Status*`. Renomear um status quebra o SQL sem aviso do compilador. | Replace Magic String with Constant |
| S9 | Baixa | `store/textos.go:46`, `:124`, `:360`, `:288` | **Erros ignorados** (`_ = json.Unmarshal`, `crit, _ := json.Marshal`, `n, _ := res.RowsAffected()`). Um JSON corrompido em `criterios_usados` passa em silêncio. | Tratar ou registrar o erro |
| S10 | Baixa | `api/textos.go:345-346` | **Comentário duplicado e desatualizado** (duas frases dizendo a mesma coisa, uma citando só o ENEM). | Remover |

### 3.3 Desempenho e escala

| # | Gravidade | Onde | Achado |
|---|---|---|---|
| P1 | Média | `store/textos.go:15-22` (`colsTexto`) | Cada linha de texto executa **4 subconsultas correlacionadas** (modalidade, notas pendentes, total e pendentes de apontamentos). Em `ListarTextos`, o custo cresce com o número de textos. |
| P2 | Média | `store/textos.go:248` e `:265` (`ListarTextosCompletos`) | **Carrega todos os apontamentos e todas as notas do banco**, mesmo quando o filtro devolve poucos textos; o descarte é feito em memória (`idx[...]`). O volume cresce com o histórico da escola inteira. |

### 3.4 Interface (Angular)

| # | Gravidade | Onde | Achado |
|---|---|---|---|
| F1 | Média | `revisao-page.ts` (322 linhas, cerca de 25 membros) | **Componente com muitas responsabilidades**: estado da tela, atalhos de teclado, impressão em PDF, navegação entre apontamentos e tratamento de erro. |
| F2 | Média | `revisao-page.ts:132`, `:222`, `:124` | **Acesso direto ao DOM** (`document.getElementById`, `document.querySelector('.trabalho')`, `window.print`), contornando o Angular e dificultando o teste. |
| F3 | Baixa | `revisao-page.ts:138-150` | `decidir` avança a seleção **antes** de a requisição terminar; se falhar, a tela já mudou de apontamento. |
| F4 | Baixa | `revisao-page.ts:174-176` e `:209` | Lógica de plural escrita duas vezes, de formas diferentes. |
| F5 | Baixa | `revisao-page.ts:253-283` (`atalho`) | Condição de guarda com 7 testes encadeados, difícil de ler. |

### 3.5 Testes, build e processo

| # | Gravidade | Achado |
|---|---|---|
| T1 | Média | **`store` não tem testes próprios**, e é a camada onde estão os defeitos D1 e D2 e a maior parte do SQL. Hoje só é exercitada de forma indireta pelos testes de `api`. `config` e `cmd/server` também não têm testes. |
| T2 | Média | **Cobertura reportada enganosa.** A CI usa `go test -coverprofile ./...` e mostra 52,0%, porque cada pacote só conta o próprio código. Com `-coverpkg=./...` o valor real é 75,2%. |
| T3 | Média | **Sem lint no front-end** (só Prettier, que a CI não roda) e sem limite mínimo de cobertura. |
| T4 | Baixa | **Nomes desatualizados:** módulo Go `corretor-textual`, `Makefile` com `docker build -t corretor-textual`, enquanto o projeto se chama `corretor-assistido`. |

## 4. Resumo

| Categoria | Achados | Alta | Média | Baixa |
|---|---|---|---|---|
| Defeitos de comportamento | 4 | 1 | 2 | 1 |
| Code smells (back-end) | 10 | 1 | 5 | 4 |
| Desempenho e escala | 2 | 0 | 2 | 0 |
| Interface | 5 | 0 | 2 | 3 |
| Testes e processo | 4 | 0 | 3 | 1 |
| **Total** | **25** | **2** | **14** | **9** |

## 5. Dívida técnica priorizada

Critério: risco para o usuário primeiro, depois custo de manutenção, depois limpeza.

1. **D1** (texto preso em "corrigindo") e **D2** (métrica incorreta): defeitos reais, correção pequena. Escrever o teste que reproduz o defeito antes de corrigir.
2. **S1** e **S2**: quebrar `agendarCorrecao` e `textos.go`. São a base para os demais ajustes.
3. **S5**, **S6**, **S7**, **S8**: eliminar duplicação e valores fixos, com ganho imediato de leitura.
4. **S3** e **S4**: simplificar `preparar` e `decidir`, movendo a regra de negócio para o domínio.
5. **T1** e **T2**: testes diretos do `store` e cobertura real na CI. Idealmente vêm antes de 3 e 4, para refatorar com segurança.
6. **P1** e **P2**: otimizar consultas quando houver volume que justifique (registrar como dívida assumida se não der tempo).
7. **F1** a **F5**, **D3**, **D4**, **S9**, **S10**, **T3**, **T4**: limpeza e endurecimento.

Estes achados alimentam os PRs de refatoração do passo 5, cada um com a técnica nomeada na coluna "Refatoração sugerida", e serão comparados com o relatório do analisador estático (passos 3 e 7).

## 6. Situação depois das refatorações

| Achado | Situação | Técnica | Onde |
|---|---|---|---|
| D1 texto preso em "corrigindo" | Corrigido | Correção de defeito, com teste de regressão | `corrigir` (`api/textos.go`) |
| D2 métrica de sucesso incorreta | Corrigido | Correção de defeito, com teste de regressão | `gravarCorrecao` (`api/textos.go`) |
| S1 `agendarCorrecao` longa (78 linhas) | Resolvido, agora com 10 linhas | Extract Method | `api/textos.go` |
| S5 validação de tamanho e resposta repetidas | Resolvido | Extract Method (`rejeitarSeExceder`, `responderTexto`) | `api/textos.go` |
| S6 transação repetida no `store` | Resolvido, 4 funções usam `emRevisao` | Extract Method | `store/textos.go` |
| S7 limites de campos fixos | Resolvido | Replace Magic Number with Symbolic Constant | `api/textos.go` |
| D4 código morto (`chaveCtx`) | Resolvido | Remove Dead Code | `api/servidor.go` |
| T1 `store` sem testes | Resolvido, 19 testes diretos | Testes de caracterização | `store/textos_test.go` |
| T2 cobertura subestimada na CI | Resolvido (`-coverpkg`) | Ajuste de pipeline | `.github/workflows/ci-cd.yml` |

Ficam como dívida assumida: S2, S3, S4, S8, S9, P1, P2, F1 a F5, D3, T3 e T4.

