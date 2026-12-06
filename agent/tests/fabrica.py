"""Dados de teste construídos a partir do MESMO clientes.json usado pelo servidor MCP.

Assim os testes do agente e do servidor partem da mesma fonte de verdade: se alguém
mudar os dados fictícios, os dois lados percebem.
"""

from __future__ import annotations

import json
from datetime import datetime
from functools import cache
from pathlib import Path

from ficha.modelos import DadosCliente, EventoTransferencia

RAIZ = Path(__file__).resolve().parents[2]
CLIENTES_JSON = RAIZ / "mcp" / "internal" / "memoria" / "clientes.json"
EXEMPLOS = RAIZ / "agent" / "exemplos"

ID_PADARIA = "3f2b8c1e-7a4d-4e5f-9b6a-1c2d3e4f5a61"
ID_TECH = "8d1e4a7c-2b3f-4c6d-a5e9-0f7b1d2c3e84"
ID_MERCADINHO = "c5a9e2d0-6f18-4b73-8e4a-9d0c1b2a3f57"

# Data da transferência usada como referência dos cálculos nos testes.
HORARIO_TRANSFERENCIA = datetime.fromisoformat("2026-12-06T14:32:00-03:00")


def _mascarar(cnpj: str) -> str:
    # Mesma máscara do servidor: só o fim da raiz e a filial ficam visíveis.
    digitos = "".join(c for c in cnpj if c.isalnum())
    return f"**.***.{digitos[5:8]}/{digitos[8:12]}-**"


@cache
def _registros() -> dict[str, dict]:
    return {r["id"]: r for r in json.loads(CLIENTES_JSON.read_text(encoding="utf-8"))}


def dados_cliente(client_id: str) -> DadosCliente:
    """Reproduz, a partir do cadastro, o que as três tools do MCP devolvem."""
    r = _registros()[client_id]
    return DadosCliente.model_validate(
        {
            "perfil": {
                "id": r["id"],
                "razao_social": r["razao_social"],
                "cnpj_mascarado": _mascarar(r["cnpj"]),
                "segmento": r["segmento"],
                "porte": r["porte"],
                "cliente_desde": r["cliente_desde"],
                "produtos": r["produtos"],
            },
            "score": {"client_id": r["id"], **r["score_interno"]},
            "resumo": {
                "client_id": r["id"],
                "limite_credito": r["limite_credito"],
                "cobrancas_vencidas": r["cobrancas_vencidas"],
                "movimentacao_3m": r["movimentacao_3m"],
            },
        }
    )


def evento(nome_exemplo: str) -> EventoTransferencia:
    """Carrega um dos eventos de exemplo da pasta agent/exemplos."""
    caminho = EXEMPLOS / f"{nome_exemplo}.json"
    return EventoTransferencia.model_validate_json(caminho.read_text(encoding="utf-8"))
