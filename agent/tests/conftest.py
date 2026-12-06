"""Configuração comum dos testes.

Regra do projeto: nenhum teste chama a API real. Remover ANTHROPIC_API_KEY não basta,
porque o SDK também encontra credenciais em perfis do `ant auth login`. Por isso a
criação do cliente Anthropic é bloqueada: os testes usam sempre um cliente falso injetado.
"""

import anthropic
import pytest


class ChamadaRealProibidaError(RuntimeError):
    pass


def _proibido(*_args, **_kwargs):
    raise ChamadaRealProibidaError("testes não podem criar um cliente Anthropic real; injete um falso")


@pytest.fixture(autouse=True)
def bloquear_api_real(monkeypatch):
    for nome in ("ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN"):
        monkeypatch.delenv(nome, raising=False)
    monkeypatch.setattr(anthropic.AsyncAnthropic, "__init__", _proibido)
    monkeypatch.setattr(anthropic.Anthropic, "__init__", _proibido)


def test_bloqueio_funciona():
    with pytest.raises(ChamadaRealProibidaError):
        anthropic.AsyncAnthropic(api_key="sk-ant-qualquer")
