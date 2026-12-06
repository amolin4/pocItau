# Decisões técnicas

| # | Decisão | Alternativas consideradas | Motivo / trade-off |
|---|---------|---------------------------|--------------------|
| 1 | Cenário: ao transferir o chat para o gerente, o agente entrega uma "ficha de contexto" do cliente | Briefing pré-reunião; copiloto por intenção | Reage a sinais da conversa, é simples de demonstrar e usa um único fluxo |
| 2 | Entrada: id do cliente (vem da sessão) + conversa com o assistente virtual | Só o cadastro do cliente | A conversa traz intenção e tom do cliente |
| 3 | Score interno vem do cadastro, com seus fatores | Calcular o score no agente ou no LLM | Mais realista e auditável; o LLM nunca calcula nem altera o score |
| 4 | O agente só sugere, o gerente decide | Executar ações | Responsible AI e menor risco |
| 5 | MCP somente leitura, com dados sensíveis mascarados no servidor | Ferramentas de escrita | Segurança e escopo de POC |
| 6 | Transporte stdio | HTTP | Mais simples para a demo; HTTP seria a evolução |
| 7 | Pipeline explícito em Python | LangGraph | Mais fácil de explicar, depurar e testar |
| 8 | LLM interpreta (intenção e tom) e redige; código busca, calcula e valida | LLM decidindo tudo | Previsibilidade, auditoria e requisito do case |
| 9 | IDs de cliente em UUID v4 | IDs sequenciais (CLI-001) | Não adivinháveis e padrão em sistemas distribuídos; custo: menos legível em logs |
| 10 | Nome do produto: "Ficha de Contexto" | "Anamnese" | Mais claro e adequado ao contexto bancário |
| 11 | Monorepo (servidor Go em `mcp/` e agente Python em `agent/`) | Dois repositórios | Um único link de entrega e histórico unificado; em produção poderiam ser separados |
| 12 | Fallback determinístico: se o LLM falhar ou a validação reprovar, a ficha sai com os dados estruturados e uma narrativa por template | Falhar a requisição | Disponibilidade para o gerente e requisito de fluxos determinísticos || 13 | SDK oficial `modelcontextprotocol/go-sdk` (v1.6) | `mark3labs/mcp-go`; implementar o JSON-RPC na mão | Mantido pelo time do MCP com o Google, gera schema das tools a partir dos tipos Go e tem transporte em memória para testes; custo: exige Go 1.25 |
| 14 | Arquitetura em camadas no `mcp/` (domínio `cliente`, casos de uso `consulta`, infra `memoria`, transporte `mcpserver`) | Tudo num pacote só | Trocar memória por banco ou stdio por HTTP mexe em uma camada só; mantida enxuta (4 pacotes) para não ser cerimônia |
| 15 | Configuração por variáveis de ambiente (`FICHA_MCP_TIMEOUT_CONSULTA`, `FICHA_MCP_NIVEL_LOG`) e logs JSON no stderr | Flags; logs no stdout | 12-factor; no stdio o stdout é exclusivo do protocolo, então log nele corromperia as mensagens |
