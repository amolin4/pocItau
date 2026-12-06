"""Linha de comando: recebe um evento de transferência (JSON) e mostra a Ficha de Contexto.

Uso:
    ficha exemplos/mercadinho.json          # ficha formatada no terminal
    ficha exemplos/mercadinho.json --json   # ficha em JSON no stdout (para integração)
"""

from __future__ import annotations

import argparse
import asyncio
import sys
from pathlib import Path

from dotenv import load_dotenv
from pydantic import ValidationError
from rich.console import Console

from ficha.apresentacao import ROTULOS_NOS, renderizar
from ficha.config import Config, ConfigInvalidaError, carregar
from ficha.grafo import Dependencias, Estado, construir_grafo
from ficha.llm import LLM
from ficha.mcp_cliente import ClienteMCP
from ficha.modelos import EventoTransferencia

SAIDA_OK, SAIDA_ERRO_DADOS, SAIDA_ENTRADA_INVALIDA = 0, 1, 2


def criar_llm(cfg: Config) -> LLM | None:
    """Sem chave de API não há LLM: o grafo segue pelo caminho determinístico."""
    return None


async def _executar(evento: EventoTransferencia, deps: Dependencias, progresso: Console) -> Estado:
    """Roda o grafo mostrando cada nó concluído; devolve o estado final."""
    estado: Estado = {}
    with progresso.status("Gerando a ficha..."):
        # "updates" informa qual nó terminou; "values" traz o estado completo a cada passo.
        async for modo, pedaco in construir_grafo().astream(
            {"evento": evento, "avisos": []}, context=deps, stream_mode=["updates", "values"]
        ):
            if modo == "values":
                estado = pedaco
                continue
            for no in pedaco:
                progresso.print(f"[green]✓[/green] {ROTULOS_NOS.get(no, no)}")
    return estado


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(prog="ficha", description="Gera a Ficha de Contexto do cliente PJ.")
    parser.add_argument("evento", type=Path, help="arquivo JSON com o evento de transferência")
    parser.add_argument("--json", action="store_true", help="imprime a ficha em JSON no stdout")
    args = parser.parse_args(argv)

    # Progresso e erros vão para o stderr; o stdout fica só com a ficha.
    progresso = Console(stderr=True)
    load_dotenv()  # lê agent/.env se existir; variáveis já definidas no ambiente têm prioridade

    try:
        cfg = carregar()
        evento = EventoTransferencia.model_validate_json(args.evento.read_text(encoding="utf-8"))
    except (ConfigInvalidaError, OSError) as erro:
        progresso.print(f"[red]Erro:[/red] {erro}")
        return SAIDA_ENTRADA_INVALIDA
    except ValidationError as erro:
        progresso.print(f"[red]Evento de transferência inválido:[/red]\n{erro}")
        return SAIDA_ENTRADA_INVALIDA

    modo = f"LLM ({cfg.modelo})" if cfg.usar_llm else "determinístico (sem ANTHROPIC_API_KEY)"
    progresso.print(f"[dim]Modo: {modo}[/dim]")

    deps = Dependencias(fonte=ClienteMCP(cfg.mcp_comando, cfg.timeout_mcp_s), llm=criar_llm(cfg))
    estado = asyncio.run(_executar(evento, deps, progresso))

    if "ficha" not in estado:
        progresso.print(
            f"[red]Não foi possível gerar a ficha:[/red] {estado.get('erro', 'erro desconhecido')}"
        )
        return SAIDA_ERRO_DADOS

    if args.json:
        print(estado["ficha"].model_dump_json(indent=2))
    else:
        renderizar(estado["ficha"], Console())
    return SAIDA_OK


if __name__ == "__main__":
    sys.exit(main())
