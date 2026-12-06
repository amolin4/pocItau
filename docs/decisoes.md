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
| 12 | Fallback determinístico: se o LLM falhar ou a validação reprovar, a ficha sai com os dados estruturados e uma narrativa por template | Falhar a requisição | Disponibilidade para o gerente e requisito de fluxos determinísticos |
| 13 | SDK oficial `modelcontextprotocol/go-sdk` (v1.6) | `mark3labs/mcp-go`; implementar o JSON-RPC na mão | Mantido pelo time do MCP com o Google, gera schema das tools a partir dos tipos Go e tem transporte em memória para testes; custo: exige Go 1.25 |
| 14 | Arquitetura em camadas no `mcp/` (domínio `cliente`, casos de uso `consulta`, infra `memoria`, transporte `mcpserver`) | Tudo num pacote só | Trocar memória por banco ou stdio por HTTP mexe em uma camada só; mantida enxuta (4 pacotes) para não ser cerimônia |
| 15 | Configuração por variáveis de ambiente (`FICHA_MCP_TIMEOUT_CONSULTA`, `FICHA_MCP_NIVEL_LOG`) e logs JSON no stderr | Flags; logs no stdout | 12-factor; no stdio o stdout é exclusivo do protocolo, então log nele corromperia as mensagens |
| 16 | CNPJ guardado completo, mas toda forma de imprimir/serializar/logar (`String`, `%#v`, JSON, `slog`) sai mascarada | Mascarar só no DTO de saída | Defesa em profundidade: um log ou serialização por engano não vaza o número; coberto por teste que procura o CNPJ em todos os bytes das respostas |
| 17 | Validação do CNPJ aceita o formato alfanumérico (em vigor desde jul/2026) | Só numérico | Mesmo algoritmo (ASCII − 48), custo zero e evita retrabalho quando os dados vierem de um banco real |
| 18 | Dinheiro em centavos (`int64`) no domínio e na saída (`*_centavos`) | `float64` em reais; string decimal | Exato (float não representa 0,10) e sem ambiguidade para o código Python; o sufixo deixa a unidade explícita |
| 19 | Uma tool por visão (`get_client_profile`, `get_client_score`, `get_relationship_summary`), todas com schema de saída e `readOnlyHint` | Uma tool que devolve tudo | Princípio do menor privilégio: cada etapa do agente pede só o que usa; o contrato tipado permite validar a resposta |
| 20 | Erros esperados viram erro de tool (`isError`) com mensagem fixa em português; falha interna vira mensagem genérica | Erro de protocolo; repassar o erro original | O agente consegue tratar e seguir com o fallback (decisão 12) sem receber detalhe interno |
| 21 | Uma linha de log de auditoria por chamada (tool, client_id, resultado, duração); ID inválido não é logado | Sem log; logar em cada camada | Rastreabilidade de quem consultou qual cliente (LGPD), sem log duplicado e sem gravar texto arbitrário |
| 22 | Dados em `clientes.json` embutido (`go:embed`) e validados pelo domínio na carga | Dados no código Go; ler arquivo em tempo de execução | Fácil de editar, sem dependência de caminho em produção e com falha na subida se o dado estiver errado |
