# Instruções da IA

Cada arquivo `.md` desta pasta é o texto de instruções de uma tarefa da IA, no estilo de uma skill:

| Arquivo | Tarefa | Resposta |
|---|---|---|
| `correcao.md` | Apontar os desvios do texto (trecho, sugestão, critério, explicação, variação). | esquema `correcao` em `../prompts.go` |
| `avaliacao.md` | Dar a nota de cada competência (ENEM) ou critério (convencional). | esquema `avaliacao` em `../prompts.go` |

## Formato

```markdown
---
nome: correcao
descricao: Para que serve esta instrução (só para quem mantém; não vai para a IA).
---

Texto enviado à IA como instrução de sistema.
```

O cabeçalho entre as linhas `---` é ignorado; só o corpo é enviado. Os arquivos entram no binário na compilação (`go:embed` em `../instrucoes.go`), então qualquer mudança exige um novo build/deploy.

## Ao editar

- Os nomes de campo citados no texto (`trecho`, `sugestao`, `criterio`, `explicacao`, `variacao`, `comentario_geral`, `chave`, `nota`, `justificativa`, `melhorar`) precisam bater com os esquemas de `../prompts.go`.
- Mantenha a regra do `trecho` como cópia exata e curta do texto: é por ela que o back-end localiza cada apontamento (`Localizar`, em `../corretor.go`).
- Mantenha as marcas `<texto_do_estudante>` e a ordem de ignorar instruções dentro delas: é a proteção contra pedidos escritos na redação.
- Este README não é carregado (só `correcao.md` e `avaliacao.md` são lidos).
