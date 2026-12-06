"""Configuração comum dos testes.

Regra do projeto: nenhum teste chama a API real. Remover ANTHROPIC_API_KEY não basta,
porque o SDK também encontra credenciais em perfis do `ant auth login`. Por isso a
criação do cliente Anthropic é bloqueada, com uma única exceção: um cliente cujo
transporte HTTP é um `httpx2.MockTransport`, que responde dentro do processo e nunca
abre conexão de rede. Isso permite testar o SDK de verdade (montagem da requisição,
parse da resposta) sem custo e sem rede.
"""

import anthropic
import httpx2
import pytest


class ChamadaRealProibidaError(RuntimeError):
    pass


def _so_offline(init_original):
    def init(self, *args, **kwargs):
        cliente_http = kwargs.get("http_client")
        transporte = getattr(cliente_http, "_transport", None)
        if not isinstance(transporte, httpx2.MockTransport):
            raise ChamadaRealProibidaError(
                "testes não podem criar um cliente Anthropic real; injete um falso "
                "ou use http_client com httpx2.MockTransport"
            )
        init_original(self, *args, **kwargs)

    return init


@pytest.fixture(autouse=True)
def bloquear_api_real(monkeypatch):
    for nome in ("ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN"):
        monkeypatch.delenv(nome, raising=False)
    for classe in (anthropic.AsyncAnthropic, anthropic.Anthropic):
        monkeypatch.setattr(classe, "__init__", _so_offline(classe.__init__))
