# Corretor Textual 3.000 — backend (POC 1.3)

API em Go do corretor assistido de produções textuais. A IA aponta os desvios, o professor decide cada um e só então a devolutiva chega ao estudante. A API também calcula as métricas da hipótese da POC: discordância entre professor e IA, auditoria de equidade por perfil sociolinguístico e ganho de qualidade entre a 1ª versão e a reescrita.

## Como rodar

Requisitos: Go 1.24 ou mais novo e um compilador C (o driver do SQLite usa cgo).

```bash
cp .env.example .env              # ajuste IA_API_KEY e ADMIN_*
set -a; source .env; set +a
SEED_EXEMPLOS=true go run ./cmd/server
```

No primeiro início, o banco é criado em `./dados/corretor.db` junto com o administrador. Sem `ADMIN_SENHA`, uma senha é gerada e aparece **uma única vez** no log. `SEED_EXEMPLOS=true` carrega os 8 textos do roteiro de demonstração, os mesmos da interface.

Sem `IA_API_KEY` nem `ANTHROPIC_API_KEY`, o servidor sobe só com a correção simulada (regras fixas), suficiente para demonstrar o fluxo.

### IA gratuita

A correção por IA usa por padrão o Google Gemini no plano gratuito, com o modelo `gemini-3.5-flash`. Gere a chave (só precisa de uma conta Google, sem cartão) em https://aistudio.google.com/apikey e coloque em `IA_API_KEY`. O motor (`internal/corretor/openai.go`) fala o formato de chat da OpenAI, então outros provedores funcionam trocando só `IA_BASE_URL` e `IA_MODELO` (exemplos no `.env.example`). Atenção à política de dados: no plano grátis do Gemini, o Google pode usar o conteúdo enviado para melhorar os produtos dele (decisão aceita para a POC; o texto vai sem matrícula, turma ou perfil do aluno). O Groq é uma alternativa grátis que não usa os dados para treino. Se o provedor recusar o JSON Schema, o motor passa a pedir só JSON (o esquema segue nas instruções). O plano gratuito tem limite de pedidos por minuto; quando estoura, o servidor espera e tenta de novo, e o professor vê "Muitas correções seguidas" se ainda assim falhar.

Com Docker:

```bash
docker build -t corretor-textual .
docker run -p 8080:8080 -v corretor-dados:/dados --env-file .env corretor-textual
```

Testes: `make testar` (ou `go test -race ./...`).

## Configuração

| Variável                                   | Padrão                                          | Para que serve                                  |
| ------------------------------------------ | ----------------------------------------------- | ----------------------------------------------- |
| `ADDR`                                     | `:8080`                                         | Endereço HTTP                                   |
| `DB_PATH`                                  | `./dados/corretor.db`                           | Arquivo SQLite                                  |
| `IA_API_KEY`                               | vazio                                           | Liga a correção por IA gratuita (prioridade)    |
| `IA_BASE_URL`                              | Gemini (`…/v1beta/openai`)                      | Provedor no formato OpenAI                      |
| `IA_MODELO`                                | `gemini-3.5-flash`                              | Modelo usado na correção                        |
| `ANTHROPIC_API_KEY`                        | vazio                                           | Liga a correção pela Claude API (paga)          |
| `ANTHROPIC_MODEL`                          | `claude-sonnet-5-5`                             | Modelo da Claude API                            |
| `ANTHROPIC_VERSION`                        | `2026-10-21`                                    | Cabeçalho `anthropic-version`                   |
| `CORRECAO_CONCORRENCIA`                    | `4`                                             | Correções simultâneas                           |
| `CORRECAO_TIMEOUT`                         | `150s`                                          | Tempo máximo de uma correção                    |
| `ADMIN_EMAIL`, `ADMIN_SENHA`, `ADMIN_NOME` | `admin@corretor.local`, gerada, `Administrador` | Primeiro administrador (só com o banco vazio)   |
| `SESSAO_DURACAO`                           | `12h`                                           | Validade do login                               |
| `MAX_UPLOAD_MB`                            | `10`                                            | Tamanho máximo de cada arquivo                  |
| `CORS_ORIGENS`                             | vazio                                           | Origens da interface web, separadas por vírgula |
| `STATIC_DIR`                               | vazio                                           | Pasta da interface, servida em `/`              |
| `SEED_EXEMPLOS`                            | `false`                                         | Carrega os textos de demonstração               |

Métricas para o Prometheus em `GET /metrics` (Golden Signals: tráfego, erros, latência e saturação da fila de correção; ver `internal/observabilidade` e `deploy/README.md`). Em produção, o proxy bloqueia essa rota para quem vem de fora.

## Perfis

| Perfil | Pode |
|---|---|
| `admin` | Cadastrar professores e outros usuários, definir critérios de correção, perfis sociolinguísticos e alerta de viés, ver textos, métricas e auditoria. **Não corrige.** |
| `professor` | Importar, corrigir, revisar, enviar devolutivas e carregar ou remover exemplos |

São os dois perfis previstos na POC. O estudante não tem conta: entra só por código e recebe a devolutiva pelo professor (PDF). Se o professor gerar um código de acesso, ele também envia redações e vê a devolutiva registrada pelas rotas públicas `/api/aluno/*`. Contas `leitura` de versões anteriores viram professor desativado na migração `003`; os códigos de acesso dos alunos estão na `004`; o admin decide se reativa.

## Fluxo de um texto

`pendente` → **corrigir** → `corrigindo` → `revisao` → **decidir cada apontamento** → **enviar** → `concluido`

- A correção roda em segundo plano: `POST /corrigir` responde `202` e o status muda para `revisao` quando termina. Com `?aguardar=true`, a chamada espera o resultado.
- Se a correção falha, o texto volta ao estado anterior e `erro_correcao` explica o motivo ao professor.
- Corrigir de novo um texto em `revisao` descarta as decisões anteriores. Um texto `concluido` não pode ser corrigido de novo.
- O envio só é aceito quando todos os apontamentos têm decisão. A devolutiva mostra só os apontamentos aceitos ou editados.

Exemplo com `curl` (o admin cadastra a professora, e é ela quem corrige):

```bash
B=http://localhost:8080
ADMIN=$(curl -s -X POST $B/api/auth/login -H 'content-type: application/json' \
  -d '{"email":"admin@escola.exemplo","senha":"..."}' | jq -r .token)
curl -s -X POST $B/api/usuarios -H "Authorization: Bearer $ADMIN" -H 'content-type: application/json' \
  -d '{"nome":"Ana","email":"ana@escola.exemplo","senha":"senha-da-ana","perfil":"professor"}'
TOKEN=$(curl -s -X POST $B/api/auth/login -H 'content-type: application/json' \
  -d '{"email":"ana@escola.exemplo","senha":"senha-da-ana"}' | jq -r .token)
H="Authorization: Bearer $TOKEN"

# Importar dois arquivos (sem aluno_codigo, o nome do arquivo vira o código)
curl -s -X POST $B/api/textos/importar -H "$H" \
  -F arquivos=@8A-07.docx -F arquivos=@8A-08.pdf \
  -F turma="8º A" -F grupo=Rural -F consentimento=true

# Corrigir e esperar
curl -s -X POST "$B/api/textos/ID/corrigir?aguardar=true" -H "$H"

# Decidir um apontamento, ou a correção inteira
curl -s -X PATCH $B/api/textos/ID/apontamentos/AID -H "$H" -H 'content-type: application/json' \
  -d '{"decisao":"editada","sugestao_final":"para a roça"}'
curl -s -X POST $B/api/textos/ID/decisoes -H "$H" -H 'content-type: application/json' -d '{"decisao":"aceita"}'

# Enviar e ver o que o estudante recebe
curl -s -X POST $B/api/textos/ID/enviar -H "$H" -H 'content-type: application/json' -d '{"comentario":"Muito bem!"}'
curl -s $B/api/textos/ID/devolutiva -H "$H"
```

## Rotas

Documentação interativa (Swagger UI) em **`/docs/`**, a partir da especificação OpenAPI em `/docs/openapi.json` (fonte: `internal/api/docs/openapi.json`). Para testar as rotas por lá, faça o login, copie o `token` e clique em **Authorize**. Ao criar ou mudar uma rota, atualize a especificação: `TestSpecCobreRotas` falha quando ela e `servidor.go` divergem.

Todas as rotas `/api` (exceto o login) exigem `Authorization: Bearer <token>`. Os erros vêm como `{"erro":{"codigo":"...","mensagem":"..."}}`, com a mensagem pronta para mostrar ao usuário.

| Método e rota                                     | Perfil            | O que faz                                                                                                |
| ------------------------------------------------- | ----------------- | -------------------------------------------------------------------------------------------------------- |
| `GET /healthz`                                    | público           | Saúde do serviço e se a IA está configurada                                                              |
| `POST /api/auth/login`                            | público           | `{email, senha}` → `{token, expira_em, usuario}`. Bloqueia 15 min após 5 senhas erradas                  |
| `POST /api/auth/logout`                           | todos             | Encerra a sessão                                                                                         |
| `GET /api/me`                                     | todos             | Usuário atual                                                                                            |
| `GET /api/config`                                 | todos             | Critérios ativos, perfis, limiar de viés, modalidade padrão, pesos convencionais e listas de itens       |
| `PUT /api/config`                                 | admin             | `{criterios, grupos, limiar_vies, modalidade_padrao?, pesos_convencionais?}`                             |
| `GET/POST /api/usuarios`                          | admin             | Lista e cria usuários `{nome, email, senha, perfil}`                                                     |
| `PATCH /api/usuarios/{id}`                        | admin             | Altera `nome`, `perfil`, `ativo` ou `senha` (encerra as sessões do usuário)                              |
| `GET /api/auditoria?limite=`                      | admin             | Quem fez o quê, sem conteúdo dos textos                                                                  |
| `GET /api/textos?status=&turma=&grupo=&aluno=`    | todos             | Lista textos com contagem de apontamentos e pendências                                                   |
| `POST /api/textos`                                | professor         | Cria a partir de texto colado `{aluno_codigo, turma, grupo, titulo, conteudo, origem_id, consentimento}` |
| `POST /api/textos/importar`                       | professor         | `multipart/form-data` com até 20 `arquivos` (PDF, TXT, DOCX) e os mesmos campos                          |
|                                                   |                   | `proposta_id` (opcional, em ambas as formas): turma e título vêm da proposta; proposta encerrada recusa  |
| `POST/DELETE /api/textos/exemplos`                | professor         | Carrega ou remove os textos de demonstração                                                              |
| `GET /api/textos/{id}`                            | todos             | Texto com apontamentos                                                                                   |
| `DELETE /api/textos/{id}`                         | professor         | Exclui o texto                                                                                           |
| `POST /api/textos/{id}/corrigir`                  | professor         | `{motor: "ia" \| "simulado"}` opcional, `?aguardar=true` opcional                                        |
| `PATCH /api/textos/{id}/apontamentos/{aid}`       | professor         | `{decisao: "aceita" \| "recusada" \| "editada" \| null, sugestao_final}`                                 |
| `POST /api/textos/{id}/decisoes`                  | professor         | Aceita ou recusa toda a correção                                                                         |
| `PUT /api/textos/{id}/comentario`                 | professor         | Comentário do professor para o estudante                                                                 |
| `PUT /api/textos/{id}/notas`                      | professor         | `{notas: [{chave, nota}]}`: valida as notas por item (ENEM `c1`..`c5`, 0 a 200; convencional, 0 a 10)    |
| `POST /api/textos/{id}/enviar`                    | professor         | Conclui e envia a devolutiva                                                                             |
| `GET /api/textos/{id}/devolutiva`                 | todos             | Texto corrigido, segmentos para exibir e lista para a reescrita                                          |
| `GET /api/propostas?situacao=`                    | todos             | Propostas de redação (abertas primeiro) com a contagem por situação, e os gêneros aceitos                |
| `POST /api/propostas`                             | professor         | `{tema, genero, enunciado, turmas, prazo, modalidade}` (`enem` ou `convencional`; padrão da config)      |
| `GET/PATCH /api/propostas/{id}`                   | todos / professor | Consultar; alterar, encerrar (`encerrada: true`) ou reabrir                                              |
| `DELETE /api/propostas/{id}`                      | professor         | Só propostas sem redações                                                                                |
| `GET /api/codigos?turma=`                         | professor         | Alunos com código de acesso ativo (o código não é devolvido: fica só o hash)                             |
| `POST /api/codigos`                               | professor         | `{alunos: [{aluno_codigo, turma, grupo}], consentimento: true}` → códigos (mostrados uma única vez)      |
| `DELETE /api/codigos/{aluno}`                     | professor         | Revoga o código do aluno                                                                                 |
| `POST /api/aluno/acesso`                          | público (código)  | `{codigo}` → matrícula, propostas abertas da turma, entregas e devolutivas                               |
| `POST /api/aluno/entregas`                        | público (código)  | Texto (JSON) ou arquivo (multipart); reenviar troca o texto enquanto a correção não começou              |
| `POST /api/aluno/devolutiva`                      | público (código)  | `{codigo, texto_id}` → devolutiva, só depois do envio pelo professor                                     |
| `GET /api/metricas?turma=&proposta=`              | todos             | Discordância geral e por critério, equidade por perfil, ganho entre versões                              |
| `GET /api/metricas/decisoes.csv?turma=&proposta=` | todos             | Uma linha por decisão, sem conteúdo nem código do estudante (com `proposta_id`)                          |

`inicio` e `fim` dos apontamentos são posições em **unidades UTF-16** no `conteudo`, as mesmas de `String.prototype.slice` no navegador.

## Decisões de projeto

**Privacidade (LGPD).**

- Estudantes entram por código, nunca pelo nome.
- O banco recusa texto sem consentimento (`CHECK (consentimento = 1)`).
- A IA recebe só o texto e os critérios. Código, turma e perfil sociolinguístico nunca saem do servidor.
- Logs e auditoria não guardam o conteúdo dos textos.
- Senhas usam PBKDF2-SHA256 (600 mil iterações). Os tokens de sessão são guardados só como hash.

**Correção por IA.**

- Usa a Messages API com saída estruturada (`output_config.format` com JSON Schema). O critério de cada apontamento fica restrito aos critérios ativos.
- O texto do estudante vai delimitado, e as instruções mandam ignorar pedidos escritos dentro dele.
- Erros temporários (429, 5xx, 529) são tentados de novo até 3 vezes.
- Cada apontamento é localizado no texto pelo trecho exato. Os que não correspondem a nenhum trecho são descartados e contados em `descartados`.
- Depois dos apontamentos, uma segunda chamada sugere as notas da modalidade (ENEM ou convencional), com justificativa, pontos a melhorar e sugestão por item. Sem a chave da API, o motor simulado estima as notas com regras simples (parágrafos, conectivos, desvios a cada 100 palavras, elementos da proposta de intervenção).

**Métricas.**

- Seguem as mesmas regras da interface da POC.
- Com os textos de exemplo, dão discordância geral de 26% e alerta de viés no perfil Rural (45%).
- Um grupo só gera alerta com pelo menos 3 decisões.

**Banco.** SQLite com WAL atende bem a escala da POC (algumas turmas). As consultas estão isoladas em `internal/store`, então trocar por PostgreSQL afeta só o driver, os parâmetros e as migrações.

## Base de demonstração

`go run ./cmd/demo -recriar` cria `dados/demo.db` com conteúdo fictício: usuários (admin, três professores e um desativado), 30 alunos identificados por matrícula (9º ano na correção convencional; 3ª série A e B no modelo ENEM), 8 propostas (aberta perto do prazo, vencida, encerrada e sem redações), redações completas montadas por parágrafos conforme o nível de cada aluno (uma passa da linha 30), reescritas, notas da IA e do professor, mais de 50 redações em todas as situações (inclusive com falha de correção e enviadas pelo aluno), decisões que geram alerta de viés em dois perfis, códigos de acesso (`DEMO-0001` a `DEMO-0003` conhecidos) e histórico das últimas semanas. Também grava em `dados/` a lista de chamada fictícia e os códigos de todos os alunos. Suba com `DB_PATH=dados/demo.db go run ./cmd/server`.

## Estrutura

```
cmd/server          ponto de entrada, administrador inicial e encerramento gracioso
cmd/demo            recria a base de demonstração (conteúdo fictício)
internal/api        rotas HTTP, autenticação por perfil, correção em segundo plano, OpenAPI e Swagger UI (docs/)
internal/corretor   motores de IA (formato OpenAI e Claude API), motor simulado e localização dos trechos
internal/extracao   leitura de PDF, DOCX e TXT
internal/metricas   discordância, equidade e ganho entre versões
internal/store      SQLite, migrações e consultas
internal/exemplos   os 8 textos do roteiro de demonstração
```

## Limitações e próximos passos

- PDFs digitalizados (imagem) são recusados com uma mensagem pedindo OCR. Redações manuscritas exigiriam reconhecimento de escrita.
- O login é por e-mail e senha. Login institucional (Google Workspace, gov.br) depende de decisão dos stakeholders.
- A interface Angular (`apps/frontend`) usa esta API em todas as telas. A correção espera o resultado (`?aguardar=true`); acompanhar o status em segundo plano fica para quando a IA real estiver ligada.
