from datetime import date

import pytest

from ficha.calculos import calcular_indicadores, gerar_alertas
from ficha.fallback import interpretar_por_heuristica, narrativa_por_template
from ficha.llm import ContextoRedacao
from ficha.modelos import Interpretacao, Narrativa
from ficha.validacao import validar_narrativa
from tests.fabrica import ID_MERCADINHO, ID_PADARIA, ID_TECH, dados_cliente, evento

REFERENCIA = date(2026, 12, 6)


def contexto_de(client_id: str, nome_exemplo: str) -> ContextoRedacao:
    dados = dados_cliente(client_id)
    indicadores = calcular_indicadores(dados, REFERENCIA)
    return ContextoRedacao(
        dados=dados,
        indicadores=indicadores,
        alertas=gerar_alertas(dados, indicadores),
        interpretacao=interpretar_por_heuristica(evento(nome_exemplo).mensagens),
    )


@pytest.mark.parametrize(
    ("nome", "intencao", "tom"),
    [
        ("padaria", "contratar crédito", "positivo"),
        ("tech", "aumentar o limite de crédito", "urgente"),
        ("mercadinho", "renegociar cobranças vencidas", "irritado"),
    ],
)
def test_heuristica_nos_exemplos(nome, intencao, tom):
    interp = interpretar_por_heuristica(evento(nome).mensagens)
    assert (interp.intencao, interp.tom) == (intencao, tom)
    assert interp.resumo.startswith("Cliente abriu a conversa")


def test_heuristica_ignora_falas_do_assistente():
    # O assistente diz "parcelamento" e "vencido", mas quem define a intenção é o cliente.
    mensagens = evento("mercadinho").mensagens
    so_assistente = [m for m in mensagens if m.autor == "assistente"]
    assert interpretar_por_heuristica(so_assistente).intencao == "atendimento geral"


@pytest.mark.parametrize(
    ("client_id", "nome"), [(ID_PADARIA, "padaria"), (ID_TECH, "tech"), (ID_MERCADINHO, "mercadinho")]
)
def test_template_sempre_passa_na_validacao(client_id, nome):
    # O template é o plano B: ele nunca pode ser reprovado pela mesma validação do LLM.
    contexto = contexto_de(client_id, nome)
    assert validar_narrativa(narrativa_por_template(contexto), contexto) == []


def test_template_do_mercadinho_traz_os_alertas_e_a_renegociacao():
    narrativa = narrativa_por_template(contexto_de(ID_MERCADINHO, "mercadinho"))
    assert "97,3%" in narrativa.texto
    assert "R$ 4.850,00" in narrativa.texto
    assert any("renegociação" in s for s in narrativa.sugestoes_de_abordagem)
    assert narrativa.sugestoes_de_abordagem[0].startswith("Comece reconhecendo")


def test_template_da_padaria_sugere_credito():
    narrativa = narrativa_por_template(contexto_de(ID_PADARIA, "padaria"))
    assert any("Perfil saudável" in s for s in narrativa.sugestoes_de_abordagem)


class TestValidacao:
    contexto = contexto_de(ID_MERCADINHO, "mercadinho")

    def _validar(self, texto: str, sugestoes: list[str] | None = None) -> list[str]:
        return validar_narrativa(
            Narrativa(texto=texto, sugestoes_de_abordagem=sugestoes or ["ok"]), self.contexto
        )

    @pytest.mark.parametrize(
        "texto",
        [
            "Score interno 480, faixa D.",
            "Limite com 97,3% em uso e só R$ 800,00 disponível.",
            "Uso de 97% do limite.",  # arredondamento legítimo
            "Entradas caíram 35% no trimestre.",
            "Cobranças vencidas de R$ 4.850,00, cerca de R$ 4,8 mil.",
            "Limite contratado de R$ 30 mil.",
        ],
    )
    def test_textos_aprovados(self, texto):
        assert self._validar(texto) == []

    @pytest.mark.parametrize(
        ("texto", "trecho_do_problema"),
        [
            ("O score interno é 520.", "score citado 520"),
            ("Cliente na faixa C.", "faixa citada C"),
            ("Uso de 90% do limite.", "percentual 90%"),
            ("Queda de 19,7% de outubro para novembro.", "percentual 19,7%"),  # cálculo feito pelo LLM
            ("Dívida de R$ 10.000,00.", "valor R$ 10.000,00"),
            ("CNPJ 34.567.890/0001-30.", "CNPJ completo"),
            ("", "narrativa vazia"),
        ],
    )
    def test_textos_reprovados(self, texto, trecho_do_problema):
        problemas = self._validar(texto)
        assert any(trecho_do_problema in p for p in problemas), problemas

    def test_sugestoes_tambem_sao_validadas(self):
        problemas = self._validar("Texto ok.", ["Ofereça R$ 50.000,00 de limite novo."])
        assert any("R$ 50.000,00" in p for p in problemas)

    def test_quantidade_de_sugestoes(self):
        assert any("sugestões" in p for p in self._validar("ok", ["a"] * 6))


def test_interpretacao_e_imutavel():
    interp = Interpretacao(intencao="x", tom="neutro", resumo="y", pontos_de_atencao=[])
    with pytest.raises(ValueError):
        interp.tom = "irritado"
