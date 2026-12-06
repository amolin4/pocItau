# mcp/: servidor MCP da Ficha de Contexto (Go)

Herda todas as regras do `../CLAUDE.md`. Este arquivo acrescenta só o que é específico do Go.

## Skill de referência
- Padrões da linguagem: **golang-master** (`.claude/skills/golang-master/SKILL.md`).
  Leia a referência do tema antes de escrever código (erros, contexto, testes, layout...).
- "The floor" da skill é obrigatório: todo erro tratado e embrulhado com `%w`, `ctx` como primeiro
  parâmetro em quem faz I/O, sem `panic` para falhas esperadas, sem valores operacionais fixos no código.

## Arquitetura (dependências sempre apontam para dentro)
```
cmd/ficha-mcp/       main: lê config, monta as dependências, roda o stdio, encerra no sinal
internal/cliente/    DOMÍNIO: entidades, ClienteID (UUID v4), CNPJ e máscara, erros de domínio
internal/consulta/   CASOS DE USO: montam as visões seguras; definem a interface Repositorio
internal/memoria/    INFRA: repositório em memória com JSON embutido (go:embed); depois vira banco
internal/mcpserver/  TRANSPORTE: registra as tools MCP, converte DTOs e traduz os erros
internal/config/     configuração via variáveis de ambiente
```
- `cliente` não importa nenhum outro pacote interno.
- Interfaces ficam do lado de quem consome (`consulta.Repositorio`), não ao lado da implementação.
- Trocar a fonte de dados = novo pacote de infra + uma linha no `main.go`.

## Regras do servidor MCP
- Somente leitura: toda tool tem `ReadOnlyHint: true`.
- Nada de dado sensível sai do servidor: o CNPJ completo nunca vai para DTO, log ou erro.
- Transporte stdio: **stdout é do protocolo**. Logs vão para o stderr (`log/slog`, JSON).
- O servidor só lê e entrega dados. Tempo de conta, % de limite, variação, alertas e score
  calculado são responsabilidade do agente (o score só é lido do cadastro).
- Erro esperado (ID inválido, cliente inexistente) volta como erro da tool, com mensagem clara;
  falha interna volta genérica.
- Dinheiro em centavos (`int64`) no domínio; nunca `float64`.
- Nomes de domínio em português (`Cliente`, `Perfil`, `RazaoSocial`); campos JSON em snake_case
  português; nomes das tools em inglês (`get_client_profile`), como combinado com o agente.

## Antes de dizer que terminou
```
gofmt -l . && go vet ./... && go test -race ./...
```
