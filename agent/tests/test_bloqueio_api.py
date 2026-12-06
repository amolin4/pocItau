import anthropic
import httpx2
import pytest

from tests.conftest import ChamadaRealProibidaError


def test_testes_nao_conseguem_criar_cliente_anthropic_real():
    with pytest.raises(ChamadaRealProibidaError):
        anthropic.AsyncAnthropic(api_key="sk-ant-qualquer")
    with pytest.raises(ChamadaRealProibidaError):
        anthropic.Anthropic()


def test_cliente_com_transporte_real_continua_bloqueado():
    with pytest.raises(ChamadaRealProibidaError):
        anthropic.AsyncAnthropic(api_key="sk-ant-qualquer", http_client=httpx2.AsyncClient())
