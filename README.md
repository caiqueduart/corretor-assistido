# Corretor Assistido

Corretor assistido de produções textuais (POC 1.3): uma ferramenta que usa IA para apoiar professores na correção e reescrita de textos de estudantes.

## Estrutura

```
corretor-assistido/
├── apps/
│   ├── frontend/   # App Angular
│   └── backend/    # API em Go (SQLite), ver apps/backend/README.md
├── deploy/         # Produção na AWS: compose, Caddy, Prometheus, Grafana e CloudFormation
├── docs/           # POC e requisitos
├── .github/        # Pipeline de CI/CD (GitHub Actions)
├── package.json    # Raiz do monorepo (npm workspaces)
└── README.md
```

## Requisitos

- Node.js 22 ou superior e npm 11 (front-end)
- Go 1.24 ou superior e um compilador C (back-end; o driver do SQLite usa cgo). Alternativa: Docker.

## Demonstração rápida

Para apresentar o sistema com dados fictícios (5 propostas, 30 alunos, mais de 50 redações em todas as situações, decisões, alerta de viés e histórico):

```bash
cd apps/backend
go run ./cmd/demo -recriar               # cria dados/demo.db (pode rodar de novo para recomeçar)
DB_PATH=dados/demo.db go run ./cmd/server
```

E, em outro terminal, `npm start` na raiz. O comando mostra as contas (admin e professores) e os códigos da Área do aluno (`DEMO-0001` a `DEMO-0003`, em http://localhost:4200/aluno). Em `dados/` ficam também a lista de chamada fictícia (importe em **Alunos › Importar cópia** para ver nomes ao lado das matrículas) e todos os códigos dos alunos.

## Como rodar

Com o Docker Desktop instalado, um comando na raiz sobe tudo:

```bash
npm install                       # só na primeira vez
npm run dev
```

O `npm run dev` (`scripts/dev.mjs`) cria `apps/backend/.env` a partir do exemplo se ele não existir (defina `ADMIN_SENHA` com 10+ caracteres), abre o Docker Desktop se estiver fechado, constrói e sobe o back-end no contêiner `corretor-assistido` (`docker-compose.yml`) e, quando ele responde, inicia o front-end. O banco fica no volume `corretor-dados` e continua entre execuções; o contêiner reinicia sozinho com o Docker.

Sem Docker, dá para rodar o back-end com Go:

```bash
cd apps/backend
cp .env.example .env
set -a; source .env; set +a
SEED_EXEMPLOS=true go run ./cmd/server
```

O front-end sobe em http://localhost:4200 e encaminha `/api` para `http://localhost:8080` (`apps/frontend/proxy.conf.json`), sem precisar de CORS. Entre com o e-mail e a senha do administrador definidos no `.env` e cadastre um professor em Administração › Usuários: é com ele que se corrige. Sem `ADMIN_SENHA`, a senha gerada aparece uma única vez no log do back-end.

> **Windows com espaço no nome do usuário:** o gcc do MinGW falha ao linkar (`cannot find C:/Users/Nome`). Instale o toolchain num caminho sem espaços, ou use o Docker.

## Implantação (AWS) e CI/CD

O sistema roda numa EC2 da AWS com Docker Compose (interface + API + Prometheus + Grafana), e a pipeline `.github/workflows/ci-cd.yml` testa todo commit e publica sozinha cada commit da `main` que passa nos testes. O passo a passo, os custos, como desligar e a justificativa da pipeline e das métricas (Golden Signals) estão em [deploy/README.md](deploy/README.md).

## Scripts da raiz

| Script               | O que faz                                     |
| -------------------- | --------------------------------------------- |
| `npm run dev`        | Sobe back-end (Docker) e front-end            |
| `npm start`          | Sobe o front-end em modo de desenvolvimento   |
| `npm run back:parar` | Para o contêiner do back-end (os dados ficam) |
| `npm run back:logs`  | Mostra o log do back-end                      |
| `npm run build`      | Gera o build de todos os apps                 |
| `npm test`           | Roda os testes de todos os apps               |
| `npm run format`     | Formata o código com Prettier                 |

Testes do back-end: `cd apps/backend && go test ./...`.

## Como o front usa a API

Todas as telas usam o back-end:

| Área                                                                | Perfil    | Rotas                                            |
| ------------------------------------------------------------------- | --------- | ------------------------------------------------ |
| Login e sessão                                                      | todos     | `/api/auth`, `/api/me`                           |
| Propostas de redação (tema, gênero, turmas, prazo)                  | professor | `/api/propostas`                                 |
| Redações: importar, corrigir, validar, registrar, PDF da devolutiva | professor | `/api/textos` (`RedacoesHttpApi`)                |
| Administração: usuários, configurações (modalidades), auditoria     | admin     | `/api/usuarios`, `/api/config`, `/api/auditoria` |
| Correções: notas por critério e validação (ENEM e convencional) | professor | `/api/textos/{id}/notas` |
| Alunos: matrícula, histórico de notas, preparar turma e códigos de acesso | professor | `/api/codigos` |
| Administração › Métricas | admin | `/api/textos?completo=true`, `/api/metricas/decisoes.csv` |
| Área do aluno (`/aluno`, sem login, só com o código) | aluno | `/api/aluno/*` |

Perfis (os mesmos da POC): o **administrador** cadastra professores e outros usuários e cuida da configuração e da auditoria, sem corrigir redações. O **professor** importa, corrige, valida e registra a devolutiva. Depois do registro, o botão "Gerar PDF para o aluno" abre a impressão do navegador só com a devolutiva; escolha "Salvar como PDF". O estudante não tem login. O professor acompanha a evolução de cada aluno em **Alunos**, e o admin vê as métricas da POC em **Administração › Métricas**.

- O token de acesso fica no `localStorage` até expirar (`SESSAO_DURACAO`, 12h por padrão). Uma resposta 401 encerra a sessão e volta ao login.
- A configuração do admin (critérios, perfis sociolinguísticos e limiar de viés) vale na importação.
- A correção espera o resultado (`?aguardar=true`). Sem `IA_API_KEY` (IA gratuita, Gemini) nem `ANTHROPIC_API_KEY`, o back-end usa o motor simulado.
- Com o banco vazio, a tela de Redações oferece "Carregar textos de exemplo".
- Propostas organizam as redações por atividade: a importação pode escolher a proposta (turma e título vêm dela), e a fila, as métricas e o CSV filtram por proposta. Proposta encerrada não recebe redações novas.
- Alunos são identificados pela **matrícula** (4 a 20 letras e números, com ao menos um número). O nome real é opcional e fica só no navegador do professor (lista de chamada local), nunca no servidor nem na IA.
- Cada proposta tem uma **modalidade de correção**: modelo ENEM (5 competências, 0 a 200, total até 1000, texto de 20 a 30 linhas) ou convencional (6 critérios de 0 a 10, média ponderada). A IA sugere a nota de cada item com justificativa, pontos a melhorar e sugestão; o professor valida na aba **Notas** da revisão, e a devolutiva só é registrada com todas as notas validadas. A página **Correções** reúne as avaliações; o admin define a modalidade padrão e os pesos em **Administração › Configurações**.
- O professor importa as redações **ou** o aluno envia pela Área do aluno (`/aluno`) com o código de acesso gerado em **Alunos › Preparar turma**. O código fica só como hash no servidor e aparece uma única vez. A devolutiva só aparece para o aluno depois que o professor envia.
- `RedacoesMockApi` (em `core/redacoes/mock/`) fica só para os testes.
