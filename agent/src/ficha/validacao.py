"""Validação da narrativa redigida pelo LLM contra os dados reais.

O LLM redige, mas não é fonte de números. Toda cifra que aparece no texto precisa
existir nos dados do MCP ou nos indicadores calculados pelo código. Se o LLM inventar,
arredondar demais ou recalcular algo (inclusive o score), a narrativa é reprovada e o
grafo usa o template.
"""

from __future__ import annotations

import re

from ficha.llm import ContextoRedacao
from ficha.modelos import Narrativa

TAMANHO_MAXIMO = 1500
MAXIMO_SUGESTOES = 5
# Tolerâncias para arredondamentos legítimos ("97%" para 97,3%; "R$ 4,8 mil" para R$ 4.850).
TOLERANCIA_PERCENTUAL = 0.51
TOLERANCIA_RELATIVA_DINHEIRO = 0.02

_RE_SCORE = re.compile(r"score[^\d\n]{0,30}?(\d{1,4})", re.IGNORECASE)
_RE_FAIXA = re.compile(r"faixa\s+([A-Za-z])\b")
_RE_PERCENTUAL = re.compile(r"(\d+(?:[.,]\d+)?)\s*%")
_RE_DINHEIRO = re.compile(
    r"R\$\s*(\d{1,3}(?:\.\d{3})*(?:,\d{1,2})?|\d+(?:,\d{1,2})?)(\s*mil\b)?", re.IGNORECASE
)
_RE_CNPJ = re.compile(r"\d{2}\.?\d{3}\.?\d{3}/?\d{4}-?\d{2}")


def _numero(texto: str) -> float:
    """'4.850,00' -> 4850.0 (formato brasileiro)."""
    return float(texto.replace(".", "").replace(",", "."))


def _percentuais_permitidos(contexto: ContextoRedacao) -> list[float]:
    ind = contexto.indicadores
    valores = [ind.uso_limite_percentual, ind.variacao_entradas_percentual]
    permitidos = [v for v in valores if v is not None]
    # "queda de 35%" usa o valor absoluto da variação negativa.
    return permitidos + [abs(v) for v in permitidos]


def _valores_permitidos_centavos(contexto: ContextoRedacao) -> list[int]:
    resumo = contexto.dados.resumo
    return [
        resumo.limite_credito.contratado_centavos,
        resumo.limite_credito.utilizado_centavos,
        contexto.indicadores.limite_disponivel_centavos,
        resumo.cobrancas_vencidas.valor_centavos,
        *(m.entradas_centavos for m in resumo.movimentacao_3m),
    ]


def validar_narrativa(narrativa: Narrativa, contexto: ContextoRedacao) -> list[str]:
    """Devolve a lista de problemas encontrados. Lista vazia = narrativa aprovada."""
    problemas: list[str] = []
    texto = "\n".join([narrativa.texto, *narrativa.sugestoes_de_abordagem])
    score = contexto.dados.score

    if not narrativa.texto.strip():
        problemas.append("narrativa vazia")
    if len(texto) > TAMANHO_MAXIMO:
        problemas.append(f"narrativa longa demais ({len(texto)} caracteres; máximo {TAMANHO_MAXIMO})")
    if not 1 <= len(narrativa.sugestoes_de_abordagem) <= MAXIMO_SUGESTOES:
        problemas.append(f"quantidade de sugestões fora de 1 a {MAXIMO_SUGESTOES}")

    # O score nunca é recalculado: qualquer número citado como score tem de ser o do cadastro.
    for citado in _RE_SCORE.findall(texto):
        if int(citado) != score.valor:
            problemas.append(f"score citado {citado} difere do cadastro ({score.valor})")
    for citada in _RE_FAIXA.findall(texto):
        if citada.upper() != score.faixa:
            problemas.append(f"faixa citada {citada} difere do cadastro ({score.faixa})")

    percentuais = _percentuais_permitidos(contexto)
    for bruto in _RE_PERCENTUAL.findall(texto):
        valor = _numero(bruto)
        if not any(abs(valor - p) <= TOLERANCIA_PERCENTUAL for p in percentuais):
            problemas.append(f"percentual {bruto}% não corresponde a nenhum indicador calculado")

    permitidos = _valores_permitidos_centavos(contexto)
    for bruto, mil in _RE_DINHEIRO.findall(texto):
        centavos = round(_numero(bruto) * (1000 if mil.strip() else 1) * 100)
        if not any(abs(centavos - v) <= max(100, v * TOLERANCIA_RELATIVA_DINHEIRO) for v in permitidos):
            problemas.append(f"valor R$ {bruto}{mil} não corresponde a nenhum dado do cliente")

    if _RE_CNPJ.search(texto):
        problemas.append("narrativa contém algo com formato de CNPJ completo")

    return problemas
