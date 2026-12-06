import json

import pytest

from ficha import cli
from ficha.modelos import Ficha
from tests.fabrica import EXEMPLOS, ID_TECH
from tests.test_mcp_cliente import precisa_do_binario


@pytest.fixture(autouse=True)
def sem_dotenv(monkeypatch):
    # Um agent/.env com chave real nunca pode ligar o LLM durante os testes.
    monkeypatch.setattr(cli, "load_dotenv", lambda: None)


@pytest.mark.integracao
@precisa_do_binario
def test_json_da_ficha_completa_sem_chave(capsys):
    codigo = cli.main([str(EXEMPLOS / "tech.json"), "--json"])

    assert codigo == cli.SAIDA_OK
    ficha = Ficha.model_validate(json.loads(capsys.readouterr().out))
    assert ficha.client_id == ID_TECH
    assert ficha.origem_narrativa == "deterministico"
    assert ficha.interpretacao.tom == "urgente"


@pytest.mark.integracao
@precisa_do_binario
@pytest.mark.parametrize("nome", ["padaria", "tech", "mercadinho"])
def test_renderiza_os_tres_exemplos(nome, capsys):
    assert cli.main([str(EXEMPLOS / f"{nome}.json")]) == cli.SAIDA_OK
    saida = capsys.readouterr().out
    assert "Ficha de Contexto" in saida
    assert "Sugestões de abordagem" in saida


def test_evento_invalido(tmp_path, capsys):
    arquivo = tmp_path / "evento.json"
    arquivo.write_text('{"client_id": "CLI-001", "horario_transferencia": "x", "mensagens": []}')
    assert cli.main([str(arquivo)]) == cli.SAIDA_ENTRADA_INVALIDA
    assert "inválido" in capsys.readouterr().err


def test_arquivo_inexistente(tmp_path):
    assert cli.main([str(tmp_path / "nao-existe.json")]) == cli.SAIDA_ENTRADA_INVALIDA


def test_servidor_mcp_ausente(monkeypatch, tmp_path, capsys):
    monkeypatch.setenv("FICHA_MCP_COMANDO", str(tmp_path / "sem-binario"))
    assert cli.main([str(EXEMPLOS / "tech.json")]) == cli.SAIDA_ERRO_DADOS
    assert "go build" in capsys.readouterr().err
