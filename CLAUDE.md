# Projeto: Ficha de Contexto (POC para case técnico)

Monorepo: `mcp/` (Go, servidor MCP somente leitura) e `agent/` (Python, agente com LLM). Dados sempre fictícios. Decisões ficam em `docs/decisoes.md`.

## Regras
- Código em português nos comentários, identificadores de domínio em português (razao_social etc.).
- IDs de cliente são UUID v4 em minúsculas.
- Commits pequenos, um por ideia, no padrão Conventional Commits (feat, fix, test, docs, chore).
- Uma branch por feature (`feat/...`), com commits nela e merge local na `main` ao final.
- NUNCA faça push sozinho: mostre o resumo dos commits e espere a autorização do autor.
- Nunca leia nem escreva `.env`; chaves de API nunca vão para o repositório.
- Rode `gofmt`, `go vet` e `go test ./...` antes de dizer que terminou.
- Explique brevemente cada decisão, porque o autor precisa defender o código numa apresentação.