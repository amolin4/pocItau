"""Integração com o servidor MCP em Go de verdade (pulado se o binário não existir)."""

import asyncio
from pathlib import Path

import pytest

from ficha.config import MCP_COMANDO_PADRAO
from ficha.mcp_cliente import ClienteMCP, FonteDadosError
from tests.fabrica import ID_MERCADINHO, ID_PADARIA, ID_TECH, dados_cliente

precisa_do_binario = pytest.mark.skipif(
    not Path(MCP_COMANDO_PADRAO).exists(),
    reason="compile o servidor: cd mcp && go build -o bin/ficha-mcp ./cmd/ficha-mcp",
)


def _buscar(client_id: str, comando: str = str(MCP_COMANDO_PADRAO)):
    return asyncio.run(ClienteMCP(comando, timeout_s=10).buscar(client_id))


@pytest.mark.integracao
@precisa_do_binario
@pytest.mark.parametrize("client_id", [ID_PADARIA, ID_TECH, ID_MERCADINHO])
def test_busca_bate_com_o_cadastro(client_id):
    # O que chega pelo MCP tem de ser exatamente o cadastro, com o CNPJ mascarado.
    assert _buscar(client_id) == dados_cliente(client_id)


@pytest.mark.integracao
@precisa_do_binario
def test_cliente_inexistente_vira_erro_de_fonte():
    with pytest.raises(FonteDadosError, match="não encontrado"):
        _buscar("00000000-0000-4000-8000-000000000000")


def test_binario_ausente_explica_como_compilar(tmp_path):
    with pytest.raises(FonteDadosError, match="go build"):
        _buscar(ID_PADARIA, comando=str(tmp_path / "nao-existe"))
