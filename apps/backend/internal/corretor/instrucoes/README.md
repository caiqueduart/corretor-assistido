# Instruções da IA

Cada arquivo `.md` desta pasta é uma parte das instruções da IA, no estilo de uma skill. A correção é **uma chamada só** à IA: as duas partes vão juntas, nesta ordem, e a resposta segue o esquema de `../prompts.go` (apontamentos, comentário geral e notas).

| Arquivo | Parte | Campos da resposta |
|---|---|---|
| `correcao.md` | Instruções gerais e os desvios do texto (trecho, sugestão, critério, explicação, variação). | `apontamentos`, `comentario_geral` |
| `avaliacao.md` | A nota de cada competência (ENEM) ou critério (convencional). Só vai quando há itens a avaliar. | `notas` |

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
