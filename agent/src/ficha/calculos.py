"""Indicadores, alertas e prioridade das seções: tudo calculado em código.

Funções puras (sem I/O, sem relógio, sem LLM): mesma entrada, mesma saída. É o que
torna a ficha auditável e testável, e garante que nenhum número dela é "inventado".
O score nunca é calculado aqui: só lido do cadastro e usado para gerar alertas.
"""

from __future__ import annotations

from datetime import date

from ficha.modelos import (
    Alerta,
    DadosCliente,
    Indicadores,
    LimiteCredito,
    MovimentoMensal,
    Secao,
    Severidade,
)

# Limites dos alertas. Ficam como constantes nomeadas para serem fáceis de achar,
# explicar e ajustar (decisão registrada em docs/decisoes.md).
USO_LIMITE_CRITICO = 95.0
USO_LIMITE_ALTO = 80.0
USO_LIMITE_MEDIO = 70.0
QUEDA_ENTRADAS = -15.0
CRESCIMENTO_FORTE = 30.0
ESTABILIDADE = 5.0  # variação dentro de ±5% conta como estável
CLIENTE_RECENTE_MESES = 24

# Ordem padrão das seções quando não há alerta (ou em caso de empate).
ORDEM_PADRAO = (Secao.SCORE, Secao.CREDITO, Secao.COBRANCAS, Secao.MOVIMENTACAO)


def formatar_reais(centavos: int) -> str:
    """12345678 -> 'R$ 123.456,78' (formato brasileiro, sem depender de locale do sistema)."""
    reais, resto = divmod(abs(centavos), 100)
    inteiro = f"{reais:,}".replace(",", ".")
    sinal = "-" if centavos < 0 else ""
    return f"{sinal}R$ {inteiro},{resto:02d}"


def formatar_percentual(valor: float) -> str:
    """75.0 -> '75,0%'. Sempre uma casa decimal, para casar com a validação da narrativa."""
    return f"{valor:.1f}%".replace(".", ",")


def meses_completos(desde: date, referencia: date) -> int:
    """Meses inteiros entre duas datas (aniversário do mês ainda não chegou = não conta)."""
    meses = (referencia.year - desde.year) * 12 + (referencia.month - desde.month)
    if referencia.day < desde.day:
        meses -= 1
    return max(meses, 0)


def texto_tempo_de_conta(meses: int) -> str:
    anos, resto = divmod(meses, 12)
    partes = []
    if anos:
        partes.append(f"{anos} ano" + ("s" if anos > 1 else ""))
    if resto or not anos:
        partes.append(f"{resto} " + ("mês" if resto == 1 else "meses"))
    return " e ".join(partes)


def uso_do_limite(limite: LimiteCredito) -> float | None:
    """Percentual do limite em uso, com 1 casa. None se não há limite contratado."""
    if limite.contratado_centavos == 0:
        return None
    return round(limite.utilizado_centavos * 100 / limite.contratado_centavos, 1)


def variacao_das_entradas(movimentacao: list[MovimentoMensal]) -> float | None:
    """Variação percentual do primeiro para o último mês. None sem base de comparação."""
    if len(movimentacao) < 2 or movimentacao[0].entradas_centavos == 0:
        return None
    inicial = movimentacao[0].entradas_centavos
    final = movimentacao[-1].entradas_centavos
    return round((final - inicial) * 100 / inicial, 1)


def _tendencia(variacao: float | None) -> str:
    if variacao is None:
        return "indefinida"
    if variacao > ESTABILIDADE:
        return "alta"
    if variacao < -ESTABILIDADE:
        return "queda"
    return "estavel"


def calcular_indicadores(dados: DadosCliente, referencia: date) -> Indicadores:
    limite = dados.resumo.limite_credito
    meses = meses_completos(dados.perfil.cliente_desde, referencia)
    variacao = variacao_das_entradas(dados.resumo.movimentacao_3m)
    return Indicadores(
        data_referencia=referencia,
        tempo_de_conta_meses=meses,
        tempo_de_conta_texto=texto_tempo_de_conta(meses),
        limite_disponivel_centavos=limite.contratado_centavos - limite.utilizado_centavos,
        uso_limite_percentual=uso_do_limite(limite),
        variacao_entradas_percentual=variacao,
        tendencia_entradas=_tendencia(variacao),
    )


def gerar_alertas(dados: DadosCliente, indicadores: Indicadores) -> list[Alerta]:
    """Aplica as regras de alerta e devolve do mais para o menos urgente."""
    alertas: list[Alerta] = []

    uso = indicadores.uso_limite_percentual
    if uso is not None and uso >= USO_LIMITE_MEDIO:
        if uso >= USO_LIMITE_CRITICO:
            severidade, titulo = Severidade.CRITICA, "Limite de crédito praticamente esgotado"
        elif uso >= USO_LIMITE_ALTO:
            severidade, titulo = Severidade.ALTA, "Limite de crédito quase esgotado"
        else:
            severidade, titulo = Severidade.MEDIA, "Uso elevado do limite de crédito"
        alertas.append(
            Alerta(
                codigo="limite_elevado",
                severidade=severidade,
                secao=Secao.CREDITO,
                mensagem=f"{titulo}: {formatar_percentual(uso)} em uso, "
                f"{formatar_reais(indicadores.limite_disponivel_centavos)} disponível.",
            )
        )

    cobrancas = dados.resumo.cobrancas_vencidas
    if cobrancas.quantidade > 0:
        plural = "s" if cobrancas.quantidade > 1 else ""
        alertas.append(
            Alerta(
                codigo="cobrancas_vencidas",
                severidade=Severidade.ALTA,
                secao=Secao.COBRANCAS,
                mensagem=f"{cobrancas.quantidade} cobrança{plural} vencida{plural} em aberto, "
                f"somando {formatar_reais(cobrancas.valor_centavos)}.",
            )
        )

    variacao = indicadores.variacao_entradas_percentual
    if variacao is not None and variacao <= QUEDA_ENTRADAS:
        alertas.append(
            Alerta(
                codigo="queda_entradas",
                severidade=Severidade.ALTA,
                secao=Secao.MOVIMENTACAO,
                mensagem=f"Entradas em queda de {formatar_percentual(abs(variacao))} nos últimos três meses.",
            )
        )
    elif variacao is not None and variacao >= CRESCIMENTO_FORTE:
        alertas.append(
            Alerta(
                codigo="crescimento_entradas",
                severidade=Severidade.INFORMATIVA,
                secao=Secao.MOVIMENTACAO,
                mensagem=f"Entradas cresceram {formatar_percentual(variacao)} nos últimos três meses "
                "(possível oportunidade).",
            )
        )

    if dados.score.faixa == "D":
        alertas.append(
            Alerta(
                codigo="score_baixo",
                severidade=Severidade.ALTA,
                secao=Secao.SCORE,
                mensagem=f"Score interno {dados.score.valor}, faixa D (a mais baixa).",
            )
        )

    if indicadores.tempo_de_conta_meses < CLIENTE_RECENTE_MESES:
        alertas.append(
            Alerta(
                codigo="cliente_recente",
                severidade=Severidade.INFORMATIVA,
                secao=Secao.SCORE,
                mensagem=f"Cliente recente: {indicadores.tempo_de_conta_texto} de relacionamento.",
            )
        )

    # sorted é estável: em empate de severidade, vale a ordem em que as regras aparecem acima.
    return sorted(alertas, key=lambda a: -a.severidade.peso)


def ordenar_secoes(alertas: list[Alerta]) -> list[Secao]:
    """Seções com alerta mais grave sobem; sem alerta, fica a ordem padrão."""

    def prioridade(secao: Secao) -> tuple[int, int]:
        peso = max((a.severidade.peso for a in alertas if a.secao == secao), default=0)
        return (-peso, ORDEM_PADRAO.index(secao))

    return sorted(ORDEM_PADRAO, key=prioridade)
