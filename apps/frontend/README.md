# Front-end do Corretor Assistido

Interface Angular 21 do corretor assistido (POC 1.3). Todas as telas usam a API em Go (`apps/backend`); o proxy de desenvolvimento (`proxy.conf.json`) manda `/api` para `http://localhost:8080`.

```bash
npm start        # http://localhost:4200 (o back-end precisa estar no ar; veja o README da raiz)
npm test         # testes unitários (Vitest)
npm run build    # build de produção em dist/
```

Os dados de exemplo e a API em memória em `src/app/core/redacoes/mock/` existem só para os testes.
