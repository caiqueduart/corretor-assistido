# Relatório do projeto final: Implantação e Entrega de Software

Projeto: Corretor Assistido. Repositório: https://github.com/caiqueduart/corretor-assistido

Legenda: **Feito** com evidência no repositório; **Colar** onde falta um print ou número que só existe fora do código.

## 1. Repositório e tag 1.0.0
- Repositório no GitHub, branch `main`.
- Tag `1.0.0` no commit `0918698`, antes das refatorações: https://github.com/caiqueduart/corretor-assistido/releases/tag/1.0.0
- **Colar:** print da página de tags e confirmação de que a professora é colaboradora.

## 2. Leitura de código e dívida técnica
- Documento: [leitura-de-codigo.md](leitura-de-codigo.md).
- Técnica: leitura baseada em cenário (fluxo de correção de uma redação) combinada com checklist.
- Resultado: 25 achados (2 altos, 14 médios, 9 baixos) com arquivo e linha, priorizados.

## 3. Análise estática (baseline)
- Ferramenta: SonarCloud, configurada em `sonar-project.properties` e no job `analise-estatica` do workflow.
- **Colar:** print do painel do SonarCloud da primeira análise (bugs, vulnerabilidades, code smells, dívida técnica em horas, duplicação, cobertura).

## 4. Pipeline de CI/CD
- Arquivo: `.github/workflows/ci-cd.yml`. Método: **Implantação Contínua** (todo commit na `main` que passa em tudo vai para a AWS, sem aprovação manual).
- Sequência e justificativa: back-end (gofmt, go vet, testes com `-race` e cobertura), front-end (testes e build), análise estática, imagens Docker, deploy na EC2 e teste de fumaça em `/healthz`. Do mais barato ao mais caro, e só publica se os testes passam. Detalhes em [../deploy/README.md](../deploy/README.md).
- **Colar:** print de uma execução verde no GitHub Actions.

## 5. Refatorações (Pull Requests)
| PR | Técnica | Achado |
|---|---|---|
| #17 | Testes de caracterização do `store` e reprodução de defeitos | T1, D1, D2 |
| #18 | Extract Method em `agendarCorrecao` (78 para 10 linhas) | S1 |
| próximo PR | Extract Method (`rejeitarSeExceder`, `responderTexto`, `emRevisao`), Replace Magic Number, Remove Dead Code, correção de D1 e D2 | S5, S6, S7, D4, D1, D2 |

## 6. Pipeline a cada PR
- O gatilho `pull_request` roda a mesma CI em cada PR.
- **Colar:** print da aba Checks de um PR.

## 7. Análise estática depois e comparação
| Métrica | Antes (1.0.0) | Depois |
|---|---|---|
| Cobertura de testes do Go (real, com `-coverpkg`) | 75,2% | 77,2% |
| Cobertura mostrada pela CI antes do ajuste | 52,0% | 77,2% |
| Testes do back-end | cerca de 39 | cerca de 60 (19 do `store` e 2 de regressão) |
| Pacote `store` com testes diretos | não | sim (61%) |
| `agendarCorrecao` | 78 linhas | 10 linhas |
| Defeitos reproduzidos e corrigidos | 0 | 2 (D1 e D2) |
| Blocos duplicados de validação e transação | 7 | 0 |
- **Colar:** print do SonarCloud depois (mesmas métricas do item 3) e a diferença.

## 8. Tag 2.0.0
- **Fazer depois do merge e da segunda análise:** `git tag -a 2.0.0 -m "..."` na `main` e `git push origin 2.0.0`.

## 9. Observabilidade (Golden Signals)
- Métricas expostas em `/metrics` com a biblioteca oficial do Prometheus (`internal/observabilidade`).
- Latência, tráfego, erros e saturação; métrica principal: **latência p95**. A justificativa está em [../deploy/README.md](../deploy/README.md).
- Coleta: `deploy/prometheus`. Dashboard: `deploy/grafana/dashboards/golden-signals.json`.
- A correção do defeito D2 fez a taxa de sucesso das correções passar a refletir a gravação real.
- **Colar:** print do dashboard do Grafana com dados.
