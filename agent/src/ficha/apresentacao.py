"""Renderização da ficha no terminal (rich). Só apresentação: nenhum cálculo novo aqui."""

from __future__ import annotations

from rich.console import Console, Group
from rich.panel import Panel
from rich.table import Table
from rich.text import Text

from ficha.calculos import formatar_percentual, formatar_reais
from ficha.modelos import Ficha, Secao, Severidade

_COR_SEVERIDADE = {
    Severidade.CRITICA: "bold white on red",
    Severidade.ALTA: "bold red",
    Severidade.MEDIA: "yellow",
    Severidade.INFORMATIVA: "cyan",
}
_COR_IMPACTO = {"positivo": "green", "neutro": "white", "negativo": "red"}
_COR_TOM = {"irritado": "bold red", "urgente": "bold yellow", "preocupado": "yellow", "positivo": "green"}

ROTULOS_NOS = {
    "buscar_dados": "Dados do cliente obtidos no servidor MCP",
    "calcular_indicadores": "Indicadores, alertas e prioridade calculados",
    "interpretar_conversa": "Conversa interpretada",
    "redigir_narrativa": "Narrativa redigida",
    "validar_narrativa": "Narrativa conferida contra os dados",
    "narrativa_por_template": "Narrativa refeita por template",
    "montar_ficha": "Ficha montada",
}


def _origem(origem: str) -> str:
    return "LLM" if origem == "llm" else "determinístico"


def _cabecalho(ficha: Ficha) -> Table:
    p, ind = ficha.perfil, ficha.indicadores
    tabela = Table.grid(padding=(0, 2))
    tabela.add_column(style="bold")
    tabela.add_column()
    tabela.add_row("CNPJ", p.cnpj_mascarado)
    tabela.add_row("Segmento / porte", f"{p.segmento} · {p.porte}")
    tabela.add_row("Cliente há", f"{ind.tempo_de_conta_texto} (desde {p.cliente_desde:%d/%m/%Y})")
    tabela.add_row("Produtos", ", ".join(p.produtos) or "nenhum")
    return tabela


def _conversa(ficha: Ficha) -> Panel:
    i = ficha.interpretacao
    linhas = [
        Text.assemble(("Intenção: ", "bold"), i.intencao),
        Text.assemble(("Tom: ", "bold"), (i.tom, _COR_TOM.get(i.tom, "white"))),
        Text(i.resumo),
        *(Text(f"• {ponto}", style="yellow") for ponto in i.pontos_de_atencao),
    ]
    return Panel(
        Group(*linhas), title=f"Conversa ({_origem(ficha.origem_interpretacao)})", border_style="blue"
    )


def _narrativa(ficha: Ficha) -> Panel:
    n = ficha.narrativa
    linhas = [Text(n.texto), Text(""), Text("Sugestões de abordagem", style="bold")]
    linhas += [Text(f"→ {s}") for s in n.sugestoes_de_abordagem]
    return Panel(
        Group(*linhas), title=f"Para o gerente ({_origem(ficha.origem_narrativa)})", border_style="green"
    )


def _alertas(ficha: Ficha) -> Panel:
    if not ficha.alertas:
        return Panel(Text("Nenhum alerta no relacionamento.", style="green"), title="Alertas")
    tabela = Table(show_header=False, box=None, padding=(0, 1))
    for a in ficha.alertas:
        tabela.add_row(Text(a.severidade.value.upper(), style=_COR_SEVERIDADE[a.severidade]), a.mensagem)
    return Panel(tabela, title="Alertas", border_style="red")


def _secao_score(ficha: Ficha) -> Panel:
    s = ficha.score
    tabela = Table(show_header=False, box=None, padding=(0, 1))
    for f in s.fatores:
        tabela.add_row(Text(f.impacto, style=_COR_IMPACTO[f.impacto]), f.nome, f.detalhe)
    titulo = f"Score interno: {s.valor} · faixa {s.faixa} (do cadastro, nunca recalculado)"
    return Panel(tabela, title=titulo)


def _secao_credito(ficha: Ficha) -> Panel:
    lim, ind = ficha.resumo.limite_credito, ficha.indicadores
    uso = formatar_percentual(ind.uso_limite_percentual) if ind.uso_limite_percentual is not None else "—"
    texto = (
        f"Contratado {formatar_reais(lim.contratado_centavos)}"
        f" · utilizado {formatar_reais(lim.utilizado_centavos)}"
        f" · disponível {formatar_reais(ind.limite_disponivel_centavos)} · uso {uso}"
    )
    return Panel(Text(texto), title="Limite de crédito")


def _secao_cobrancas(ficha: Ficha) -> Panel:
    c = ficha.resumo.cobrancas_vencidas
    if c.quantidade == 0:
        return Panel(Text("Nenhuma cobrança vencida.", style="green"), title="Cobranças vencidas")
    return Panel(
        Text(f"{c.quantidade} em aberto, somando {formatar_reais(c.valor_centavos)}"),
        title="Cobranças vencidas",
    )


def _secao_movimentacao(ficha: Ficha) -> Panel:
    ind = ficha.indicadores
    tabela = Table(show_header=True, box=None, padding=(0, 2))
    tabela.add_column("Mês")
    tabela.add_column("Entradas", justify="right")
    for m in ficha.resumo.movimentacao_3m:
        tabela.add_row(m.mes, formatar_reais(m.entradas_centavos))
    variacao = (
        formatar_percentual(ind.variacao_entradas_percentual)
        if ind.variacao_entradas_percentual is not None
        else "—"
    )
    return Panel(tabela, title=f"Movimentação (variação {variacao}, tendência {ind.tendencia_entradas})")


_SECOES = {
    Secao.SCORE: _secao_score,
    Secao.CREDITO: _secao_credito,
    Secao.COBRANCAS: _secao_cobrancas,
    Secao.MOVIMENTACAO: _secao_movimentacao,
}


def renderizar(ficha: Ficha, console: Console) -> None:
    console.print(
        Panel(
            _cabecalho(ficha),
            title=f"[bold]Ficha de Contexto · {ficha.perfil.razao_social}[/bold]",
            border_style="bold",
        )
    )
    console.print(_conversa(ficha))
    console.print(_narrativa(ficha))
    console.print(_alertas(ficha))
    # A ordem das seções vem dos alertas: o que é mais urgente aparece primeiro.
    for secao in ficha.ordem_secoes:
        console.print(_SECOES[secao](ficha))
    for aviso in ficha.avisos:
        console.print(Text(f"⚠ {aviso}", style="yellow"))
