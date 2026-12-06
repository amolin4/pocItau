from datetime import date

import pytest

from ficha.calculos import (
    calcular_indicadores,
    formatar_percentual,
    formatar_reais,
    gerar_alertas,
    meses_completos,
    ordenar_secoes,
    texto_tempo_de_conta,
    uso_do_limite,
    variacao_das_entradas,
)
from ficha.modelos import LimiteCredito, MovimentoMensal, Secao, Severidade
from tests.fabrica import ID_MERCADINHO, ID_PADARIA, ID_TECH, dados_cliente

REFERENCIA = date(2026, 12, 6)


@pytest.mark.parametrize(
    ("centavos", "esperado"),
    [
        (0, "R$ 0,00"),
        (5, "R$ 0,05"),
        (485_000, "R$ 4.850,00"),
        (5_000_000, "R$ 50.000,00"),
        (-150, "-R$ 1,50"),
    ],
)
def test_formatar_reais(centavos, esperado):
    assert formatar_reais(centavos) == esperado


def test_formatar_percentual():
    assert formatar_percentual(97.33) == "97,3%"


@pytest.mark.parametrize(
    ("desde", "esperado"),
    [
        (date(2019, 3, 12), 92),  # dia 6 < 12: o 93º mês ainda não completou
        (date(2019, 3, 6), 93),  # exatamente no aniversário do mês
        (date(2026, 12, 6), 0),
        (date(2027, 1, 1), 0),  # data futura não gera tempo negativo
    ],
)
def test_meses_completos(desde, esperado):
    assert meses_completos(desde, REFERENCIA) == esperado


@pytest.mark.parametrize(
    ("meses", "esperado"),
    [(0, "0 meses"), (1, "1 mês"), (12, "1 ano"), (19, "1 ano e 7 meses"), (92, "7 anos e 8 meses")],
)
def test_texto_tempo_de_conta(meses, esperado):
    assert texto_tempo_de_conta(meses) == esperado


def test_uso_do_limite_sem_limite_contratado():
    assert uso_do_limite(LimiteCredito(contratado_centavos=0, utilizado_centavos=0)) is None


def test_variacao_sem_base():
    meses = [
        MovimentoMensal(mes="2026-09", entradas_centavos=0),
        MovimentoMensal(mes="2026-10", entradas_centavos=10),
    ]
    assert variacao_das_entradas(meses) is None
    assert variacao_das_entradas(meses[:1]) is None


# Os três perfis combinados: cada um deve produzir indicadores e alertas coerentes.
@pytest.mark.parametrize(
    ("client_id", "tempo", "uso", "variacao", "tendencia", "alertas", "ordem"),
    [
        (
            ID_PADARIA,
            "7 anos e 8 meses",
            24.0,
            3.2,
            "estavel",
            [],
            [Secao.SCORE, Secao.CREDITO, Secao.COBRANCAS, Secao.MOVIMENTACAO],
        ),
        (
            ID_TECH,
            "1 ano e 7 meses",
            75.0,
            72.2,
            "alta",
            [
                ("limite_elevado", Severidade.MEDIA),
                ("crescimento_entradas", Severidade.INFORMATIVA),
                ("cliente_recente", Severidade.INFORMATIVA),
            ],
            [Secao.CREDITO, Secao.SCORE, Secao.MOVIMENTACAO, Secao.COBRANCAS],
        ),
        (
            ID_MERCADINHO,
            "10 anos e 11 meses",
            97.3,
            -35.0,
            "queda",
            [
                ("limite_elevado", Severidade.CRITICA),
                ("cobrancas_vencidas", Severidade.ALTA),
                ("queda_entradas", Severidade.ALTA),
                ("score_baixo", Severidade.ALTA),
            ],
            [Secao.CREDITO, Secao.SCORE, Secao.COBRANCAS, Secao.MOVIMENTACAO],
        ),
    ],
    ids=["padaria", "tech", "mercadinho"],
)
def test_perfis_combinados(client_id, tempo, uso, variacao, tendencia, alertas, ordem):
    dados = dados_cliente(client_id)
    indicadores = calcular_indicadores(dados, REFERENCIA)

    assert indicadores.tempo_de_conta_texto == tempo
    assert indicadores.uso_limite_percentual == uso
    assert indicadores.variacao_entradas_percentual == variacao
    assert indicadores.tendencia_entradas == tendencia

    gerados = gerar_alertas(dados, indicadores)
    assert [(a.codigo, a.severidade) for a in gerados] == alertas
    assert ordenar_secoes(gerados) == ordem


def test_mensagens_dos_alertas_do_mercadinho():
    dados = dados_cliente(ID_MERCADINHO)
    mensagens = {a.codigo: a.mensagem for a in gerar_alertas(dados, calcular_indicadores(dados, REFERENCIA))}
    assert "97,3% em uso" in mensagens["limite_elevado"]
    assert "R$ 800,00 disponível" in mensagens["limite_elevado"]
    assert "3 cobranças vencidas" in mensagens["cobrancas_vencidas"]
    assert "R$ 4.850,00" in mensagens["cobrancas_vencidas"]
    assert "35,0%" in mensagens["queda_entradas"]


def test_calculos_nao_alteram_o_score():
    dados = dados_cliente(ID_MERCADINHO)
    antes = dados.score.model_dump()
    gerar_alertas(dados, calcular_indicadores(dados, REFERENCIA))
    assert dados.score.model_dump() == antes
