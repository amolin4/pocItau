"""Grafo do agente (LangGraph).

            ┌─→ buscar_dados ──→ calcular_indicadores ─┐
    START ──┤      │ (falha no MCP)                    ├─→ redigir_narrativa ─→ validar_narrativa
            │      └──────────→ END                    │                            │      │
            └─→ interpretar_conversa ──────────────────┘              (aprovada)    │      │ (reprovada)
                                                                     montar_ficha ←─┘      ↓
                                                                          ↑      narrativa_por_template
                                                                          └────────────────┘

- buscar_dados e interpretar_conversa não dependem um do outro: rodam em paralelo.
- O LLM só aparece em interpretar_conversa e redigir_narrativa. Sem LLM (sem chave) ou
  com falha dele, os mesmos nós usam o caminho determinístico e registram um aviso.
- Dependências (fonte de dados e LLM) chegam pelo context_schema, não pelo estado:
  o estado guarda dados da ficha, o contexto guarda "com quem falar".
"""

from __future__ import annotations

import operator
from dataclasses import dataclass
from datetime import UTC, datetime
from typing import Annotated, Literal, TypedDict

from langgraph.graph import END, START, StateGraph
from langgraph.graph.state import CompiledStateGraph
from langgraph.runtime import Runtime
from langgraph.types import Command

from ficha.calculos import calcular_indicadores, gerar_alertas, ordenar_secoes
from ficha.fallback import interpretar_por_heuristica, narrativa_por_template
from ficha.llm import LLM, ContextoRedacao, LLMError
from ficha.mcp_cliente import FonteDados, FonteDadosError
from ficha.modelos import (
    Alerta,
    DadosCliente,
    EventoTransferencia,
    Ficha,
    Indicadores,
    Interpretacao,
    Narrativa,
    Origem,
    Secao,
)
from ficha.validacao import validar_narrativa as conferir_narrativa

AVISO_SEM_CHAVE = "Modo sem chave de API: interpretação por heurística e narrativa por template."


@dataclass(frozen=True)
class Dependencias:
    fonte: FonteDados
    llm: LLM | None  # None = sem chave de API


class Estado(TypedDict, total=False):
    evento: EventoTransferencia
    dados: DadosCliente
    indicadores: Indicadores
    alertas: list[Alerta]
    ordem_secoes: list[Secao]
    interpretacao: Interpretacao
    origem_interpretacao: Origem
    narrativa: Narrativa
    origem_narrativa: Origem
    problemas_validacao: list[str]
    # Ramos paralelos podem registrar avisos ao mesmo tempo: o reducer concatena.
    avisos: Annotated[list[str], operator.add]
    erro: str
    ficha: Ficha


async def buscar_dados(
    estado: Estado, runtime: Runtime[Dependencias]
) -> Command[Literal["calcular_indicadores", "__end__"]]:
    try:
        dados = await runtime.context.fonte.buscar(estado["evento"].client_id)
    except FonteDadosError as erro:
        # Sem dados não há ficha confiável: encerra com a mensagem de erro para o gerente.
        return Command(goto=END, update={"erro": str(erro)})
    return Command(goto="calcular_indicadores", update={"dados": dados})


def calcular(estado: Estado) -> dict:
    referencia = estado["evento"].horario_transferencia.date()
    indicadores = calcular_indicadores(estado["dados"], referencia)
    alertas = gerar_alertas(estado["dados"], indicadores)
    return {"indicadores": indicadores, "alertas": alertas, "ordem_secoes": ordenar_secoes(alertas)}


async def interpretar_conversa(estado: Estado, runtime: Runtime[Dependencias]) -> dict:
    mensagens = estado["evento"].mensagens
    llm = runtime.context.llm
    if llm is None:
        return {
            "interpretacao": interpretar_por_heuristica(mensagens),
            "origem_interpretacao": "deterministico",
            "avisos": [AVISO_SEM_CHAVE],
        }
    try:
        interpretacao = await llm.interpretar(mensagens)
    except LLMError as erro:
        return {
            "interpretacao": interpretar_por_heuristica(mensagens),
            "origem_interpretacao": "deterministico",
            "avisos": [f"LLM indisponível na interpretação ({erro}); usada a heurística."],
        }
    return {"interpretacao": interpretacao, "origem_interpretacao": "llm"}


def _contexto(estado: Estado) -> ContextoRedacao:
    return ContextoRedacao(
        dados=estado["dados"],
        indicadores=estado["indicadores"],
        alertas=estado["alertas"],
        interpretacao=estado["interpretacao"],
    )


async def redigir_narrativa(estado: Estado, runtime: Runtime[Dependencias]) -> dict:
    contexto = _contexto(estado)
    llm = runtime.context.llm
    if llm is None:
        # O aviso de "sem chave" já foi registrado na interpretação.
        return {"narrativa": narrativa_por_template(contexto), "origem_narrativa": "deterministico"}
    try:
        narrativa = await llm.redigir(contexto)
    except LLMError as erro:
        return {
            "narrativa": narrativa_por_template(contexto),
            "origem_narrativa": "deterministico",
            "avisos": [f"LLM indisponível na redação ({erro}); usado o template."],
        }
    return {"narrativa": narrativa, "origem_narrativa": "llm"}


def validar_narrativa(estado: Estado) -> dict:
    return {"problemas_validacao": conferir_narrativa(estado["narrativa"], _contexto(estado))}


def rota_validacao(estado: Estado) -> Literal["montar_ficha", "narrativa_por_template"]:
    # O template é montado só com dados conferidos; reprovação só faz sentido para o LLM.
    reprovada = estado["origem_narrativa"] == "llm" and estado["problemas_validacao"]
    return "narrativa_por_template" if reprovada else "montar_ficha"


def usar_template(estado: Estado) -> dict:
    problemas = "; ".join(estado["problemas_validacao"])
    return {
        "narrativa": narrativa_por_template(_contexto(estado)),
        "origem_narrativa": "deterministico",
        "avisos": [f"Narrativa do LLM reprovada na validação ({problemas}); usado o template."],
    }


def montar_ficha(estado: Estado) -> dict:
    dados = estado["dados"]
    ficha = Ficha(
        client_id=estado["evento"].client_id,
        gerada_em=datetime.now(UTC),
        perfil=dados.perfil,
        score=dados.score,
        resumo=dados.resumo,
        indicadores=estado["indicadores"],
        alertas=estado["alertas"],
        ordem_secoes=estado["ordem_secoes"],
        interpretacao=estado["interpretacao"],
        origem_interpretacao=estado["origem_interpretacao"],
        narrativa=estado["narrativa"],
        origem_narrativa=estado["origem_narrativa"],
        avisos=estado.get("avisos", []),
    )
    return {"ficha": ficha}


def construir_grafo() -> CompiledStateGraph:
    grafo = StateGraph(Estado, context_schema=Dependencias)
    grafo.add_node("buscar_dados", buscar_dados)
    grafo.add_node("calcular_indicadores", calcular)
    grafo.add_node("interpretar_conversa", interpretar_conversa)
    grafo.add_node("redigir_narrativa", redigir_narrativa)
    grafo.add_node("validar_narrativa", validar_narrativa)
    grafo.add_node("narrativa_por_template", usar_template)
    grafo.add_node("montar_ficha", montar_ficha)

    # Duas arestas saindo de START: os dois ramos começam juntos.
    grafo.add_edge(START, "buscar_dados")
    grafo.add_edge(START, "interpretar_conversa")
    # buscar_dados decide o próximo passo via Command (segue ou encerra com erro).
    # A redação espera os DOIS ramos terminarem (aresta de junção).
    grafo.add_edge(["calcular_indicadores", "interpretar_conversa"], "redigir_narrativa")
    grafo.add_edge("redigir_narrativa", "validar_narrativa")
    grafo.add_conditional_edges("validar_narrativa", rota_validacao)
    grafo.add_edge("narrativa_por_template", "montar_ficha")
    grafo.add_edge("montar_ficha", END)
    # Sem checkpointer: o grafo roda direto até a ficha, sem pausas para o gerente.
    return grafo.compile()


async def gerar_ficha(evento: EventoTransferencia, dependencias: Dependencias) -> Estado:
    """Executa o grafo e devolve o estado final (com `ficha` ou com `erro`)."""
    return await construir_grafo().ainvoke({"evento": evento, "avisos": []}, context=dependencias)
