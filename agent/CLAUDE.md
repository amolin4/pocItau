# agent/: agente da Ficha de Contexto (Python 3.12)

Herda todas as regras do `../CLAUDE.md`. Este arquivo acrescenta só o que é específico do Python.

## Ambiente
- venv local em `agent/.venv`. Dependências **fixadas** no `pyproject.toml` (a API do LangGraph muda entre versões).
- Instalação: `python3.12 -m venv .venv && .venv/bin/pip install -e '.[dev]'`.

## Arquitetura
```
src/ficha/modelos.py      contratos Pydantic (dados do MCP, evento, indicadores, ficha)
src/ficha/mcp_cliente.py  fonte de dados: servidor MCP em Go via stdio
src/ficha/calculos.py     funções PURAS: tempo de conta, % do limite, variação, alertas, prioridade
src/ficha/llm.py          interface do LLM + implementação Anthropic
src/ficha/fallback.py     caminho determinístico: heurística da conversa + narrativa por template
src/ficha/validacao.py    confere a narrativa do LLM contra os dados
src/ficha/grafo.py        StateGraph do LangGraph; dependências via context_schema
src/ficha/cli.py          linha de comando (rich)
```

## Regras
- O LLM **interpreta e redige**; o código **busca, calcula e valida**. O LLM nunca escolhe o
  `client_id`, nunca chama tools e nunca calcula nem altera o score.
- Sem `ANTHROPIC_API_KEY` o agente roda inteiro pelo fallback; com a chave, usa o LLM sem mudar código.
- **Nenhum teste chama a API real**: o `conftest.py` bloqueia a criação do cliente Anthropic.
- Dinheiro em centavos (`int`) em todo o fluxo; formatar em reais só na apresentação.
- Datas de referência vêm do evento (horário da transferência), nunca de `datetime.now()` nos cálculos.

## Antes de dizer que terminou
```
.venv/bin/ruff format --check . && .venv/bin/ruff check . && .venv/bin/pytest
```
