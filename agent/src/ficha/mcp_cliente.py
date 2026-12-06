"""Fonte de dados do agente: o servidor MCP em Go, acessado via stdio.

O grafo depende só da interface `FonteDados`; esta é a implementação real.
Nos testes entra uma fonte falsa, e trocar o transporte (stdio → HTTP) muda só este arquivo.
"""

from __future__ import annotations

import asyncio
import os
from typing import Protocol

from mcp import ClientSession, StdioServerParameters
from mcp.client.stdio import stdio_client
from mcp.types import CallToolResult, TextContent
from pydantic import BaseModel, ValidationError

from ficha.modelos import DadosCliente, PerfilCliente, ResumoRelacionamento, ScoreInterno


class FonteDadosError(Exception):
    """Falha ao obter os dados do cliente. A mensagem é segura para mostrar ao gerente."""


class FonteDados(Protocol):
    async def buscar(self, client_id: str) -> DadosCliente: ...


class ClienteMCP:
    """Abre uma sessão stdio com o servidor Go por ficha e chama as três tools em paralelo."""

    def __init__(self, comando: str, timeout_s: float) -> None:
        self._comando = comando
        self._timeout_s = timeout_s

    async def buscar(self, client_id: str) -> DadosCliente:
        if not os.path.exists(self._comando):
            raise FonteDadosError(
                f"servidor MCP não encontrado em {self._comando}; compile com "
                "'cd mcp && go build -o bin/ficha-mcp ./cmd/ficha-mcp'"
            )
        parametros = StdioServerParameters(command=self._comando)
        argumentos = {"client_id": client_id}
        try:
            # Um timeout para a operação inteira: subir o processo, handshake e as 3 chamadas.
            async with asyncio.timeout(self._timeout_s):
                # Os logs do servidor (stderr) não devem poluir a saída da CLI.
                with open(os.devnull, "w") as descarte:
                    async with (
                        stdio_client(parametros, errlog=descarte) as (leitura, escrita),
                        ClientSession(leitura, escrita) as sessao,
                    ):
                        await sessao.initialize()
                        # As três tools são independentes: em paralelo, a ficha sai mais rápido.
                        perfil, score, resumo = await asyncio.gather(
                            sessao.call_tool("get_client_profile", argumentos),
                            sessao.call_tool("get_client_score", argumentos),
                            sessao.call_tool("get_relationship_summary", argumentos),
                        )
        except TimeoutError as erro:
            raise FonteDadosError(f"o servidor MCP não respondeu em {self._timeout_s:g}s") from erro
        except Exception as erro:
            # Fronteira com um processo externo: qualquer falha vira um erro de domínio
            # com mensagem estável; o original fica encadeado para diagnóstico.
            raise FonteDadosError(f"falha ao consultar o servidor MCP: {erro}") from erro

        dados = DadosCliente(
            perfil=_converter(perfil, PerfilCliente, "get_client_profile"),
            score=_converter(score, ScoreInterno, "get_client_score"),
            resumo=_converter(resumo, ResumoRelacionamento, "get_relationship_summary"),
        )
        _conferir_mesmo_cliente(client_id, dados)
        return dados


def _converter[M: BaseModel](resultado: object, modelo: type[M], tool: str) -> M:
    """Valida a resposta da tool contra o contrato Pydantic do agente."""
    if not isinstance(resultado, CallToolResult):
        raise FonteDadosError(f"{tool}: resposta inesperada do servidor MCP")
    if resultado.is_error:
        # A mensagem do servidor já é segura (ex.: "cliente não encontrado...").
        textos = [c.text for c in resultado.content if isinstance(c, TextContent)]
        raise FonteDadosError(f"{tool}: {' '.join(textos) or 'erro sem mensagem'}")
    if resultado.structured_content is None:
        raise FonteDadosError(f"{tool}: resposta sem conteúdo estruturado")
    try:
        return modelo.model_validate(resultado.structured_content)
    except ValidationError as erro:
        raise FonteDadosError(f"{tool}: resposta fora do contrato esperado") from erro


def _conferir_mesmo_cliente(client_id: str, dados: DadosCliente) -> None:
    # Defesa contra misturar clientes: as três visões têm de ser do cliente pedido.
    ids = {dados.perfil.id, dados.score.client_id, dados.resumo.client_id}
    if ids != {client_id}:
        raise FonteDadosError("o servidor MCP devolveu dados de outro cliente")
