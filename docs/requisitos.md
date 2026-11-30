# Requisitos

Prioridades: **Alta** (indispensável para o lançamento), **Média** (importante, mas não impede a operação inicial), **Baixa** (desejável).

## Requisitos funcionais

| ID   | Descrição                                                                          | Prioridade |
| ---- | ---------------------------------------------------------------------------------- | ---------- |
| RF01 | O usuário deve se autenticar para acessar o sistema.                               | Alta       |
| RF02 | O sistema deve permitir o cadastro de usuários.                                    | Alta       |
| RF03 | O sistema deve ter os perfis de professor e de administrador.                      | Alta       |
| RF04 | O professor deve enviar a produção textual do aluno em arquivo PDF, TXT ou DOCX.   | Alta       |
| RF05 | A IA deve avaliar o texto e gerar uma correção segundo os critérios de correção.   | Alta       |
| RF06 | O professor deve aceitar ou negar a correção da IA como um todo.                   | Alta       |
| RF07 | O professor deve poder ajustar o resultado da IA antes de validá-lo.               | Alta       |
| RF08 | O administrador deve cadastrar os professores e os demais usuários.                | Alta       |
| RF09 | O professor deve gerar a devolutiva validada em PDF para entregar ao aluno.        | Alta       |
| RF10 | O professor deve organizar as redações em propostas (tema, gênero, turmas, prazo). | Média      |
| RF11 | O aluno pode enviar a redação e ver a devolutiva registrada com um código de acesso, sem conta. | Média      |
| RF12 | A correção deve dar nota por critério, com justificativa, pontos a melhorar e sugestão, em duas modalidades: modelo ENEM (5 competências de 0 a 200, total até 1000) e convencional (gramática, coesão, coerência, argumentação, estrutura e clareza, de 0 a 10). | Alta       |
| RF13 | O administrador deve definir a modalidade padrão das propostas e os critérios e pesos da correção convencional. | Média      |

## Perfis

| Perfil        | Pode                                                                                                                           |
| ------------- | ------------------------------------------------------------------------------------------------------------------------------ |
| Administrador | Cadastrar e gerenciar usuários, definir critérios e perfis sociolinguísticos, ver a auditoria.                                 |
| Professor     | Criar propostas, importar redações, pedir a correção da IA, aceitar, recusar ou ajustar, registrar a devolutiva e gerar o PDF. |

O estudante não tem conta: é identificado pela matrícula (o nome nunca entra no sistema) e recebe do professor o PDF da devolutiva validada. Se o professor gerar um código de acesso, o estudante também pode enviar redações e ver a devolutiva registrada na Área do aluno (RF11). O administrador não corrige redações.

## Critérios de correção

- Erros apontados no texto: ortografia e pontuação (o admin pode ligar concordância e maiúsculas).
- Notas, conforme a modalidade da proposta:
  - **Modelo ENEM:** as 5 competências oficiais, notas 0, 40, 80, 120, 160 ou 200; total até 1000. O texto deve ter de 20 a 30 linhas: fora disso o sistema avisa o professor e o aluno, sem bloquear (a contagem de um texto digitado é estimada, ~70 caracteres por linha).
  - **Convencional:** gramática e ortografia, coesão, coerência, argumentação, estrutura textual, clareza e organização, de 0 a 10; a nota é a média ponderada (pesos de 1 a 3 definidos pelo admin). Redações sem proposta usam esta modalidade.

## Regras de negócio

| ID   | Regra                                                                                   |
| ---- | --------------------------------------------------------------------------------------- |
| RN01 | Nenhuma devolutiva chega ao estudante sem a validação do professor.                     |
| RN02 | Só entram no sistema textos de estudantes cujas famílias deram consentimento informado. |
| RN03 | Só o professor importa, corrige, valida e registra devolutivas.                         |
| RN04 | O PDF da devolutiva só pode ser gerado depois do registro, com as correções validadas.  |
| RN05 | As notas da IA são sugestões: a devolutiva só é registrada com todas as notas validadas pelo professor, e só a nota dele chega ao estudante. |
| RN06 | O estudante é identificado pela matrícula; matrícula, turma e perfil nunca vão para a IA. |

## Requisitos não funcionais

| ID    | Descrição                                                                                                    |
| ----- | ------------------------------------------------------------------------------------------------------------ |
| RNF01 | Os dados dos estudantes seguem base legal definida e minimização de dados.                                   |
| RNF02 | O sistema deve permitir auditar o feedback por perfil sociolinguístico e por grupo demográfico.              |
| RNF03 | O sistema deve registrar a discordância entre professor e IA e as versões do texto, para as métricas da POC. |
