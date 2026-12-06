"""Configuração do agente, lida de variáveis de ambiente.

Recebe o ambiente como parâmetro (em vez de ler os.environ direto) para que os
testes sejam isolados. Quem carrega o .env é a CLI, não este módulo.
"""

from __future__ import annotations

import os
from collections.abc import Mapping
from dataclasses import dataclass
from pathlib import Path

MODELO_PADRAO = "claude-opus-5-5"

# agent/src/ficha/config.py -> parents[3] é a raiz do monorepo.
_RAIZ_MONOREPO = Path(__file__).resolve().parents[3]
MCP_COMANDO_PADRAO = _RAIZ_MONOREPO / "mcp" / "bin" / "ficha-mcp"


class ConfigInvalidaError(ValueError):
    """Alguma variável de ambiente tem valor inválido."""


@dataclass(frozen=True)
class Config:
    modelo: str
    mcp_comando: str
    timeout_mcp_s: float
    timeout_llm_s: float
    # A chave fica aqui só para ser entregue ao cliente Anthropic; nunca é logada.
    anthropic_api_key: str | None

    @property
    def usar_llm(self) -> bool:
        """O LLM entra em ação só quando a chave existe: sem mudança de código."""
        return self.anthropic_api_key is not None

    def __repr__(self) -> str:
        # Evita que a chave apareça em logs ou mensagens de erro por engano.
        chave = "***" if self.anthropic_api_key else None
        return (
            f"Config(modelo={self.modelo!r}, mcp_comando={self.mcp_comando!r}, "
            f"timeout_mcp_s={self.timeout_mcp_s}, timeout_llm_s={self.timeout_llm_s}, "
            f"anthropic_api_key={chave})"
        )


def _segundos(env: Mapping[str, str], nome: str, padrao: float) -> float:
    bruto = env.get(nome, "").strip()
    if not bruto:
        return padrao
    try:
        valor = float(bruto)
    except ValueError as erro:
        raise ConfigInvalidaError(f"{nome}={bruto!r} não é um número") from erro
    if valor <= 0:
        raise ConfigInvalidaError(f"{nome}={bruto!r} deve ser positivo")
    return valor


def carregar(env: Mapping[str, str] | None = None) -> Config:
    """Monta a configuração a partir do ambiente (os.environ por padrão)."""
    env = os.environ if env is None else env
    chave = env.get("ANTHROPIC_API_KEY", "").strip() or None
    return Config(
        modelo=env.get("FICHA_MODELO", "").strip() or MODELO_PADRAO,
        mcp_comando=env.get("FICHA_MCP_COMANDO", "").strip() or str(MCP_COMANDO_PADRAO),
        timeout_mcp_s=_segundos(env, "FICHA_TIMEOUT_MCP", 10.0),
        timeout_llm_s=_segundos(env, "FICHA_TIMEOUT_LLM", 120.0),
        anthropic_api_key=chave,
    )
