import anthropic
import pytest

from tests.conftest import ChamadaRealProibidaError


def test_testes_nao_conseguem_criar_cliente_anthropic_real():
    with pytest.raises(ChamadaRealProibidaError):
        anthropic.AsyncAnthropic(api_key="sk-ant-qualquer")
    with pytest.raises(ChamadaRealProibidaError):
        anthropic.Anthropic()
