# ficha-mcp

Servidor MCP **somente leitura** que entrega ao agente os dados do cliente PJ para montar a
Ficha de Contexto na transferência para o gerente. Dados fictícios, transporte stdio.

## Rodar

```bash
go build -o bin/ficha-mcp ./cmd/ficha-mcp
./bin/ficha-mcp          # fala MCP pelo stdin/stdout; logs JSON no stderr
```

Requer Go 1.25+ (exigência do SDK oficial do MCP).

| Variável | Padrão | Uso |
|---|---|---|
| `FICHA_MCP_TIMEOUT_CONSULTA` | `2s` | tempo máximo de cada chamada de tool |
| `FICHA_MCP_NIVEL_LOG` | `info` | `debug`, `info`, `warn` ou `error` |

## Tools

Todas recebem `{"client_id": "<uuid v4 minúsculo>"}`. O ID vem da sessão do gerente e é passado
pelo código do agente, nunca escolhido pelo LLM. Todas são `readOnlyHint: true` e têm schema de saída.

| Tool | Devolve |
|---|---|
| `get_client_profile` | `id`, `razao_social`, `cnpj_mascarado`, `segmento`, `porte`, `cliente_desde` (AAAA-MM-DD), `produtos` |
| `get_client_score` | `client_id`, `valor` (0–1000), `faixa` (A–D), `fatores[]` (`nome`, `impacto`, `detalhe`) |
| `get_relationship_summary` | `client_id`, `limite_credito` (`contratado_centavos`, `utilizado_centavos`), `cobrancas_vencidas` (`quantidade`, `valor_centavos`), `movimentacao_3m[]` (`mes` AAAA-MM, `entradas_centavos`) |

Dinheiro sai em **centavos (inteiro)**. Tempo de conta, % de uso do limite, variação da movimentação
e alertas são calculados pelo agente. O score é só lido.

Erros (ID inválido, cliente inexistente, tempo esgotado, falha interna) voltam como resultado com
`isError: true` e mensagem segura em português; a sessão continua ativa.

## Clientes de teste

| Cliente | `client_id` |
|---|---|
| Padaria Pão Quente | `3f2b8c1e-7a4d-4e5f-9b6a-1c2d3e4f5a61` |
| Tech Soluções Digitais | `8d1e4a7c-2b3f-4c6d-a5e9-0f7b1d2c3e84` |
| Mercadinho Bom Preço | `c5a9e2d0-6f18-4b73-8e4a-9d0c1b2a3f57` |

## Arquitetura

```
cmd/ficha-mcp       main: config → repositório → casos de uso → servidor MCP
internal/cliente    domínio (Cliente, ID, CNPJ mascarado, regras)
internal/consulta   casos de uso: visões seguras Perfil, Score, ResumoRelacionamento
internal/memoria    repositório em memória (clientes.json embutido)
internal/mcpserver  tools MCP, DTOs, tradução de erros, log de auditoria
internal/config     variáveis de ambiente
```

## Verificar

```bash
gofmt -l . && go vet ./... && go test -race ./...
```
