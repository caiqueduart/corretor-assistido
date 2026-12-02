# Implantação na AWS, CI/CD e observabilidade

Este guia sobe o Corretor Assistido numa máquina EC2 da AWS, com deploy automático pelo GitHub Actions e métricas no Prometheus e no Grafana. Atende aos itens 4, 6 e 9 do trabalho de Implantação e Entrega de Software.

## Arquitetura

```
                 GitHub (push na main)
                         │
              GitHub Actions (ci-cd.yml)
   testes Go + testes Angular → imagens Docker → GHCR
                         │ SSH
                         ▼
 ┌──────────────── EC2 t3.small (Ubuntu 24.04, Docker) ───────────────┐
 │                                                                   │
 │  Internet ──443/80──► web (Caddy + Angular) ──/api──► backend (Go) │
 │                          │ /grafana                     │ /metrics │
 │                          ▼                              ▼          │
 │                       grafana ◄────────────────── prometheus       │
 │                                                                   │
 │  volumes: corretor-dados (SQLite), prometheus-dados, grafana-dados │
 └───────────────────────────────────────────────────────────────────┘
```

- **web**: o Caddy serve a interface Angular, encaminha `/api`, `/docs` e `/healthz` para a API e `/grafana` para o Grafana. Ele obtém sozinho o certificado HTTPS do Let's Encrypt para o endereço `IP.sslip.io` (o sslip.io devolve o próprio IP, então não é preciso comprar domínio).
- **backend**: a API em Go com SQLite, sem porta exposta para fora. O `/metrics` só é lido pelo Prometheus na rede interna (o Caddy responde 404 para quem tenta de fora).
- **prometheus** coleta as métricas a cada 15 s e guarda 30 dias. **grafana** já sobe com a fonte de dados e o painel "Golden Signals" prontos (`deploy/grafana`).
- Tudo numa máquina só, com `docker compose`, porque é o mais barato que atende o trabalho. A infraestrutura é descrita como código em `deploy/aws/cloudformation.yml`.

## Quanto custa

Preços on-demand em `us-east-1` (Norte da Virgínia), a região mais barata:

| Recurso | Custo aproximado |
| --- | --- |
| EC2 t3.small (2 vCPU, 2 GB), 24 h por dia | US$ 15,20/mês |
| Disco gp3 de 20 GB | US$ 1,60/mês |
| IP público fixo (Elastic IP) | US$ 3,65/mês |
| Tráfego de saída (até 100 GB) | grátis |
| **Total** | **≈ US$ 20,50/mês (≈ US$ 0,70/dia)** |

Com US$ 100 de crédito, dá uns 4 meses ligado direto. Com `t3.micro` (1 GB, mais apertado para o Grafana) cai para ≈ US$ 13/mês. A stack cria também um **alerta de custo** que manda e-mail quando o gasto do mês passa de 80% do limite (US$ 25 por padrão) ou quando a previsão passa do limite.

> A correção por IA usa o plano gratuito do Google Gemini (`IA_API_KEY`, sem custo e sem cartão; a chave sai em https://aistudio.google.com/apikey). Sem chave nenhuma, o sistema usa o motor simulado, que basta para a apresentação. A Claude API (`ANTHROPIC_API_KEY`) continua disponível, mas é paga à parte.

## Passo a passo (uma vez só)

### 1. Criar o par de chaves SSH na AWS

1. Entre no console da AWS e escolha a região **N. Virginia (us-east-1)** no canto superior direito.
2. Vá em **EC2 › Rede e segurança › Pares de chaves › Criar par de chaves**.
3. Nome `corretor-deploy`, tipo **ED25519**, formato **.pem**. O arquivo `corretor-deploy.pem` é baixado: guarde-o e não o coloque no repositório.

### 2. Criar a infraestrutura (CloudFormation)

1. Vá em **CloudFormation › Criar pilha › Com novos recursos**.
2. Escolha **Fazer upload de um arquivo de modelo** e envie `deploy/aws/cloudformation.yml`.
3. Nome da pilha `corretor-assistido`. Em **ChaveSSH** escolha `corretor-deploy`, preencha **EmailAlertaCusto** e deixe o resto como está.
4. Avance até o fim e clique em **Enviar**. Em 2 a 3 minutos o status fica `CREATE_COMPLETE`.
5. Abra a aba **Saídas** e anote o **IP** e o **Dominio** (algo como `3.90.12.34.sslip.io`).

Espere uns 3 minutos depois disso para o servidor terminar de instalar o Docker.

### 3. Configurar o GitHub

No repositório, vá em **Settings › Secrets and variables › Actions**.

Aba **Secrets** (valores escondidos):

| Nome | Valor |
| --- | --- |
| `EC2_SSH_KEY` | conteúdo inteiro do `corretor-deploy.pem` (abra no bloco de notas e cole, incluindo as linhas `-----BEGIN` e `-----END`) |
| `ADMIN_SENHA` | senha do administrador do sistema (10+ caracteres) |
| `GRAFANA_SENHA` | senha do usuário `admin` do Grafana |
| `IA_API_KEY` | opcional, chave grátis do Gemini (AI Studio); liga a correção por IA |
| `ANTHROPIC_API_KEY` | opcional, Claude API (paga); só vale sem `IA_API_KEY` |

Aba **Variables**:

| Nome | Valor |
| --- | --- |
| `EC2_HOST` | o IP da saída da pilha |
| `DOMINIO` | o domínio da saída da pilha (`IP.sslip.io`) |
| `ADMIN_EMAIL` | opcional, e-mail do admin (padrão `admin@escola.exemplo`) |
| `GRAFANA_ANONIMO` | opcional, `true` deixa ver o Grafana sem login (útil na apresentação) |
| `SEED_EXEMPLOS` | opcional, `true` (padrão) carrega as redações de exemplo |
| `IA_MODELO` | opcional, modelo da IA (padrão `gemini-3.5-flash`) |
| `IA_BASE_URL` | opcional, outro provedor no formato OpenAI (padrão Gemini) |

### 4. Publicar

Faça um push na `main` (ou, em **Actions › CI/CD › Run workflow**, rode na `main`). Quando o job **Deploy na AWS** ficar verde, o sistema está no ar:

- Sistema: `https://IP.sslip.io`
- Swagger: `https://IP.sslip.io/docs/`
- Grafana: `https://IP.sslip.io/grafana/` (usuário `admin`, senha `GRAFANA_SENHA`)

A partir daí, todo commit na `main` que passar nos testes é publicado sozinho.

## Como desligar (para não gastar crédito)

- **Pausar** (ex.: entre a entrega e a apresentação): **EC2 › Instâncias › corretor-assistido › Estado da instância › Interromper**. Para de cobrar a máquina; disco e IP continuam (≈ US$ 5/mês). Para voltar, **Iniciar instância**: o IP é o mesmo e os dados continuam lá.
- **Apagar tudo** (depois da nota): **CloudFormation › corretor-assistido › Excluir**. Remove máquina, disco, IP, grupo de segurança e alerta, e a cobrança para. Os dados do SQLite são apagados juntos.
- Depois de apagar, remova a variável `EC2_HOST` no GitHub para a pipeline parar de tentar o deploy (os testes continuam rodando).

## Comandos úteis no servidor

```bash
ssh -i corretor-deploy.pem ubuntu@IP
cd /opt/corretor
docker compose ps                 # estado dos contêineres
docker compose logs -f backend    # log da API
docker compose restart backend
```

## Pipeline de CI/CD (`.github/workflows/ci-cd.yml`)

**Método: Implantação Contínua (Continuous Deployment).** Todo commit em qualquer branch e todo Pull Request passa pela Integração Contínua. Todo commit que chega à `main` e passa em todas as etapas vai para produção sem aprovação manual. Escolhemos implantação, e não só entrega contínua, porque o projeto tem testes automáticos dos dois lados, um único ambiente e deploy reversível (cada imagem tem a tag do commit, então voltar é redeployar o commit anterior).

| Etapa | Quando roda | Por quê, nesta ordem |
| --- | --- | --- |
| 1. Back-end: `gofmt`, `go vet`, `go test -race` com cobertura | todo push e PR | Barata e rápida: falha cedo em formatação, erros de análise estática, condições de corrida e regressões |
| 1. Front-end: `npm ci`, testes (Vitest), `ng build` de produção | todo push e PR, em paralelo com o back | `npm ci` instala exatamente o lockfile; o build de produção valida os budgets de tamanho |
| 2. Imagens Docker | só se as duas anteriores passaram | Garante que os Dockerfiles constroem. Na `main` e em tags `v*` as imagens são publicadas no GHCR com a tag do commit (e `latest` ou a versão) |
| 3. Deploy na EC2 | só na `main`, depois das imagens | Copia o compose e as configurações, gera o `.env` a partir dos Secrets, faz `docker compose pull` e `up -d` |
| 4. Teste de fumaça | depois do deploy | Chama `/healthz` no endereço público; se não responder em 2,5 min a pipeline falha e mostra os logs |

Tags `v1.0.0` e `v2.0.0` (itens 1 e 8 do trabalho) geram imagens com a versão (`1.0.0`, `2.0.0`) no GHCR.

## Observabilidade (item 9)

A API expõe `/metrics` (biblioteca oficial `prometheus/client_golang`, pacote `apps/backend/internal/observabilidade`). As métricas cobrem os quatro **Golden Signals** do livro de SRE do Google:

| Golden Signal | Métrica | Consulta no painel |
| --- | --- | --- |
| Latência | `corretor_http_duracao_segundos` (histograma por rota) | p50, p95 e p99 com `histogram_quantile` |
| Tráfego | `corretor_http_requisicoes_total` | requisições por segundo, por rota |
| Erros | `corretor_http_requisicoes_total{status=~"5.."}` | % de respostas 5xx |
| Saturação | `corretor_correcoes_em_andamento` / `corretor_correcoes_capacidade` | % da fila de correções ocupada |

**Métrica principal escolhida: latência p95 da API.** O professor corrige dezenas de redações por sessão e a correção espera a resposta (`?aguardar=true`); se a latência sobe, a ferramenta deixa de ser útil em sala, mesmo sem erro nenhum. O p95 mostra o que a maioria dos usuários sente sem ser distorcido por um caso isolado, ao contrário da média. A saturação da fila complementa: a correção por IA é a operação mais lenta e tem limite de concorrência (`CORRECAO_CONCORRENCIA`), então fila cheia antecipa a piora da latência. Por isso há também `corretor_correcao_duracao_segundos` e `corretor_correcoes_total{motor,resultado}`.

As rotas são rotuladas pelo padrão do roteador (`GET /api/textos/{id}`), nunca pelo caminho com o id, para não criar uma série nova a cada redação.

## Testar a mesma pilha no computador

Com o Docker Desktop:

```bash
docker build -t corretor-backend apps/backend
docker build -t corretor-web -f apps/frontend/Dockerfile .
cd deploy
cp .env.example .env    # preencha ADMIN_SENHA e GRAFANA_SENHA, e use IMAGEM_WEB=corretor-web e IMAGEM_BACKEND=corretor-backend
docker compose up -d
```

Abra http://localhost e http://localhost/grafana/.
