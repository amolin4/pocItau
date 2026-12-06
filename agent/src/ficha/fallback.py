"""Caminho determinístico: entra quando não há chave de API, o LLM falha ou a validação reprova.

- `interpretar_por_heuristica`: intenção e tom por palavras-chave na fala do cliente.
- `narrativa_por_template`: texto montado só com dados e números já calculados.

É menos fluente que o LLM, mas é previsível, auditável e nunca inventa um número.
"""

from __future__ import annotations

import unicodedata

from ficha.calculos import formatar_percentual, formatar_reais
from ficha.llm import ContextoRedacao
from ficha.modelos import Interpretacao, Mensagem, Narrativa, Severidade, Tom

# Intenções e as palavras que as indicam (texto já sem acento e em minúsculas).
# Vence a intenção com mais ocorrências; empate fica com a que aparece primeiro.
_INTENCOES: list[tuple[str, tuple[str, ...]]] = [
    ("renegociar cobranças vencidas", ("renegoci", "vencid", "atrasad", "divida", "debito")),
    ("aumentar o limite de crédito", ("aumentar o limite", "aumento de limite", "mais limite", "limite")),
    ("contratar crédito", ("capital de giro", "emprestimo", "financiamento", "credito")),
    ("tirar dúvidas sobre cobrança, boleto ou Pix", ("pix", "boleto", "cobranca", "tarifa")),
    ("encerrar ou cancelar produto", ("cancelar", "encerrar", "cancelamento")),
]
_INTENCAO_PADRAO = "atendimento geral"

# Tons em ordem de prioridade: se houver sinal de irritação, ele prevalece sobre os demais.
_TONS: list[tuple[Tom, tuple[str, ...]]] = [
    ("irritado", ("absurdo", "ridiculo", "pessimo", "inaceitavel", "ninguem resolve", "terceira vez", "!!")),
    ("urgente", ("urgencia", "urgente", "hoje ainda", "agora", "imediat", "vence amanha")),
    ("preocupado", ("preocupad", "dificuldade", "apertad", "nao consigo", "caiu", "cairam")),
    ("positivo", ("obrigad", "otimo", "excelente", "perfeito")),
]

_LIMITE_TRECHO = 160


def _normalizar(texto: str) -> str:
    """Minúsculas e sem acento: 'Urgência' e 'urgencia' contam igual."""
    sem_acento = unicodedata.normalize("NFKD", texto).encode("ascii", "ignore").decode("ascii")
    return sem_acento.lower()


def _trecho(texto: str) -> str:
    return texto if len(texto) <= _LIMITE_TRECHO else texto[: _LIMITE_TRECHO - 1].rstrip() + "…"


def interpretar_por_heuristica(mensagens: list[Mensagem]) -> Interpretacao:
    falas = [m.texto for m in mensagens if m.autor == "cliente"]
    texto = _normalizar(" ".join(falas))

    contagens = [(sum(texto.count(p) for p in palavras), intencao) for intencao, palavras in _INTENCOES]
    melhor = max(contagens, key=lambda c: c[0])  # max devolve o primeiro em caso de empate
    intencao = melhor[1] if melhor[0] > 0 else _INTENCAO_PADRAO

    tom: Tom = next((t for t, palavras in _TONS if any(p in texto for p in palavras)), "neutro")

    if falas:
        resumo = f'Cliente abriu a conversa dizendo: "{_trecho(falas[0])}"'
        if len(falas) > 1:
            resumo += f' Última fala antes da transferência: "{_trecho(falas[-1])}"'
    else:
        resumo = "O cliente não escreveu nada antes da transferência."

    pontos = []
    if tom == "irritado":
        pontos.append("Cliente demonstra irritação: reconheça o problema antes de qualquer oferta.")
    if tom == "urgente":
        pontos.append("Cliente tem prazo curto: confirme a data limite logo no início.")

    return Interpretacao(intencao=intencao, tom=tom, resumo=resumo, pontos_de_atencao=pontos)


def narrativa_por_template(contexto: ContextoRedacao) -> Narrativa:
    dados, ind, alertas, interp = (
        contexto.dados,
        contexto.indicadores,
        contexto.alertas,
        contexto.interpretacao,
    )
    perfil, score = dados.perfil, dados.score

    partes = [
        f"{perfil.razao_social} ({perfil.segmento}, porte {perfil.porte}) é cliente há "
        f"{ind.tempo_de_conta_texto}, com score interno {score.valor} (faixa {score.faixa}).",
        f"Na conversa com o assistente virtual, o cliente quer {interp.intencao} e o tom é {interp.tom}.",
    ]
    relevantes = [a for a in alertas if a.severidade != Severidade.INFORMATIVA]
    if relevantes:
        partes.append("Atenção: " + " ".join(a.mensagem for a in relevantes))
    else:
        uso = (
            f"{formatar_percentual(ind.uso_limite_percentual)} do limite em uso"
            if ind.uso_limite_percentual is not None
            else "sem limite de crédito contratado"
        )
        partes.append(f"Relacionamento sem alertas: {uso} e nenhuma cobrança vencida.")

    return Narrativa(texto=" ".join(partes), sugestoes_de_abordagem=_sugestoes(contexto))


def _sugestoes(contexto: ContextoRedacao) -> list[str]:
    codigos = {a.codigo: a for a in contexto.alertas}
    interp = contexto.interpretacao
    sugestoes = []

    if interp.tom == "irritado":
        sugestoes.append("Comece reconhecendo o problema relatado e evite ofertas antes de resolvê-lo.")
    if "cobrancas_vencidas" in codigos:
        cobrancas = contexto.dados.resumo.cobrancas_vencidas
        sugestoes.append(
            f"Apresente opções de renegociação para as cobranças vencidas "
            f"({formatar_reais(cobrancas.valor_centavos)}) antes de qualquer novo crédito."
        )
    limite = codigos.get("limite_elevado")
    if limite and limite.severidade in (Severidade.CRITICA, Severidade.ALTA):
        sugestoes.append("Avalie pedidos de crédito com cautela: o limite atual está quase todo em uso.")
    if "score_baixo" in codigos:
        sugestoes.append("Score na faixa D: novas concessões dependem de análise da área de crédito.")
    if "crescimento_entradas" in codigos:
        sugestoes.append(
            "Entradas em crescimento: há espaço para conversar sobre ampliação de limite e produtos."
        )
    if "cliente_recente" in codigos:
        sugestoes.append("Relacionamento recente: aproveite para entender o momento e os planos da empresa.")
    intencao = _normalizar(interp.intencao)
    pede_credito = "credito" in intencao or "limite" in intencao
    limite_folgado = limite is None or limite.severidade == Severidade.MEDIA
    perfil_saudavel = (
        contexto.dados.score.faixa in ("A", "B") and "cobrancas_vencidas" not in codigos and limite_folgado
    )
    if pede_credito and perfil_saudavel:
        sugestoes.append(
            f"Perfil saudável (score faixa {contexto.dados.score.faixa}, sem cobranças vencidas): "
            "bom momento para apresentar as condições de crédito."
        )
    if interp.tom == "urgente":
        sugestoes.append("Confirme o prazo do cliente e diga com clareza o que é possível resolver hoje.")
    if not sugestoes:
        sugestoes.append("Confirme a necessidade do cliente e apresente as opções adequadas ao perfil.")
    return sugestoes[:4]
