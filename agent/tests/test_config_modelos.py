from datetime import date

import pytest
from pydantic import ValidationError

from ficha.config import MODELO_PADRAO, ConfigInvalidaError, carregar
from ficha.modelos import EventoTransferencia, PerfilCliente

ID_PADARIA = "3f2b8c1e-7a4d-4e5f-9b6a-1c2d3e4f5a61"


class TestCarregarConfig:
    def test_sem_variaveis_usa_padroes_e_desliga_llm(self):
        cfg = carregar({})
        assert cfg.modelo == MODELO_PADRAO
        assert cfg.mcp_comando.endswith("mcp/bin/ficha-mcp")
        assert cfg.usar_llm is False

    def test_chave_presente_liga_llm_sem_mudar_codigo(self):
        cfg = carregar({"ANTHROPIC_API_KEY": "sk-ant-teste"})
        assert cfg.usar_llm is True

    def test_chave_so_com_espacos_conta_como_ausente(self):
        assert carregar({"ANTHROPIC_API_KEY": "   "}).usar_llm is False

    def test_repr_nunca_mostra_a_chave(self):
        assert "sk-ant-segredo" not in repr(carregar({"ANTHROPIC_API_KEY": "sk-ant-segredo"}))

    @pytest.mark.parametrize("valor", ["abc", "0", "-5"])
    def test_timeout_invalido(self, valor):
        with pytest.raises(ConfigInvalidaError):
            carregar({"FICHA_TIMEOUT_MCP": valor})


class TestEventoTransferencia:
    def _evento(self, **alteracoes):
        base = {
            "client_id": ID_PADARIA,
            "horario_transferencia": "2026-12-06T14:32:00-03:00",
            "mensagens": [{"autor": "cliente", "texto": "Oi", "horario": "2026-12-06T14:30:00-03:00"}],
        }
        return EventoTransferencia.model_validate(base | alteracoes)

    def test_evento_valido(self):
        assert self._evento().client_id == ID_PADARIA

    @pytest.mark.parametrize(
        "alteracoes",
        [
            {"client_id": ID_PADARIA.upper()},
            {"client_id": "CLI-001"},
            {"horario_transferencia": "2026-12-06T14:32:00"},  # sem fuso
            {"mensagens": []},
            {"mensagens": [{"autor": "gerente", "texto": "x", "horario": "2026-12-06T14:30:00-03:00"}]},
            {"mensagens": [{"autor": "cliente", "texto": "  ", "horario": "2026-12-06T14:30:00-03:00"}]},
        ],
        ids=["id-maiusculo", "id-sequencial", "sem-fuso", "sem-mensagens", "autor-invalido", "texto-vazio"],
    )
    def test_evento_invalido(self, alteracoes):
        with pytest.raises(ValidationError):
            self._evento(**alteracoes)


def test_modelos_sao_imutaveis():
    perfil = PerfilCliente(
        id=ID_PADARIA,
        razao_social="X",
        cnpj_mascarado="**.***.678/0001-**",
        segmento="Varejo",
        porte="ME",
        cliente_desde=date(2020, 1, 1),
        produtos=[],
    )
    with pytest.raises(ValidationError):
        perfil.razao_social = "Outro"
