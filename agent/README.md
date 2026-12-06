# ficha-agente

Agente que monta a **Ficha de Contexto** quando o chat do assistente virtual é transferido para o
gerente: busca os dados do cliente no servidor MCP (`../mcp`), calcula indicadores e alertas,
interpreta a conversa e redige um resumo com sugestões de abordagem.

## Rodar

```bash
# 1. servidor MCP (uma vez)
cd ../mcp && go build -o bin/ficha-mcp ./cmd/ficha-mcp && cd ../agent

# 2. ambiente Python 3.12
python3.12 -m venv .venv && .venv/bin/pip install -e '.[dev]'
# (se o venv vier sem pip: python3.12 -m venv --without-pip .venv &&
#  python3.12 -m pip --python .venv/bin/python install pip)

# 3. gerar uma ficha
.venv/bin/ficha exemplos/mercadinho.json          # formatada no terminal
.venv/bin/ficha exemplos/tech.json --json         # JSON no stdout
```

**Sem chave de API** o agente roda inteiro pelo caminho determinístico (heurística + template).
Para usar o LLM, copie `.env.example` para `.env` e preencha `ANTHROPIC_API_KEY`: o agente passa a
usá-lo automaticamente, sem mudar código.

| Variável | Padrão | Uso |
|---|---|---|
| `ANTHROPIC_API_KEY` | vazia | liga o LLM quando preenchida |
| `FICHA_MODELO` | `claude-opus-5-5` | modelo usado na interpretação e na redação |
| `FICHA_MCP_COMANDO` | `../mcp/bin/ficha-mcp` | binário do servidor MCP |
| `FICHA_TIMEOUT_MCP` | `10` | segundos para obter os dados no MCP |
| `FICHA_TIMEOUT_LLM` | `120` | segundos por chamada ao modelo |

## Grafo (LangGraph)

```
            ┌─→ buscar_dados ──→ calcular_indicadores ─┐
    START ──┤      └─(falha no MCP)→ END               ├─→ redigir_narrativa ─→ validar_narrativa
            └─→ interpretar_conversa ──────────────────┘                          │        │
                                                              montar_ficha ←─(ok)─┘        │ (reprovada)
                                                                   ↑                        ↓
                                                                   └── narrativa_por_template
```

| Etapa | Quem faz |
|---|---|
| Buscar dados (3 tools MCP em paralelo) | código |
| Tempo de conta, % do limite, variação, alertas, ordem das seções | código (`calculos.py`) |
| Intenção e tom da conversa | LLM, ou heurística sem chave/falha |
| Narrativa e sugestões | LLM, ou template sem chave/falha |
| Conferir números, score e CNPJ da narrativa | código (`validacao.py`) |

O LLM nunca escolhe o `client_id`, nunca chama tools e nunca calcula nem altera o score.

## Alertas

| Alerta | Regra | Severidade |
|---|---|---|
| Limite de crédito | uso ≥ 70% / ≥ 80% / ≥ 95% | média / alta / crítica |
| Cobranças vencidas | quantidade > 0 | alta |
| Queda de entradas | variação ≤ −15% (primeiro → último mês) | alta |
| Crescimento de entradas | variação ≥ +30% | informativa |
| Score baixo | faixa D (lida do cadastro) | alta |
| Cliente recente | menos de 24 meses de conta | informativa |

Seções com alerta mais grave aparecem primeiro na ficha.

## Verificar

```bash
.venv/bin/ruff format --check . && .venv/bin/ruff check . && .venv/bin/pytest
```

Nenhum teste chama a API: o `conftest.py` só permite criar o cliente Anthropic com transporte
HTTP falso. Os testes marcados `integracao` sobem o servidor Go real (pulados se o binário não existir).
