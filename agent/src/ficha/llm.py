"""Camada de LLM: a interface que o grafo usa.

O grafo conhece só o protocolo `LLM`. Sem chave de API não existe LLM (None) e o grafo
segue pelo caminho determinístico; com a chave, entra a implementação Anthropic.
O LLM tem dois papéis e só eles: interpretar a conversa e redigir a narrativa.
"""

from __future__ import annotations

from dataclasses import dataclass
from typing import Protocol

from ficha.modelos import Alerta, DadosCliente, Indicadores, Interpretacao, Mensagem, Narrativa


class LLMError(Exception):
    """Falha do LLM (rede, recusa, resposta fora do formato). O grafo cai no fallback."""


@dataclass(frozen=True)
class ContextoRedacao:
    """Tudo o que a redação da narrativa pode usar: dados do MCP e números já calculados."""

    dados: DadosCliente
    indicadores: Indicadores
    alertas: list[Alerta]
    interpretacao: Interpretacao


class LLM(Protocol):
    async def interpretar(self, mensagens: list[Mensagem]) -> Interpretacao: ...

    async def redigir(self, contexto: ContextoRedacao) -> Narrativa: ...
