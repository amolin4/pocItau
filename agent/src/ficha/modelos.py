"""Contratos de dados do agente (Pydantic).

Três grupos:
1. o que vem do servidor MCP (perfil, score, resumo de relacionamento);
2. o que vem do evento de transferência (conversa com o assistente virtual);
3. o que o agente produz (indicadores, alertas, interpretação, narrativa, ficha).

Validar na fronteira garante que um dado malformado falha cedo, com mensagem clara,
em vez de virar um número errado na ficha do gerente.
"""

from __future__ import annotations

from datetime import date, datetime
from enum import StrEnum
from typing import Annotated, Literal

from pydantic import AfterValidator, BaseModel, ConfigDict, Field, StringConstraints

# UUID v4 em minúsculas, mesma regra do servidor MCP.
_PADRAO_UUID_V4 = r"^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"
ClienteID = Annotated[str, StringConstraints(pattern=_PADRAO_UUID_V4)]

# Dinheiro sempre em centavos inteiros: float não representa 0,10 exatamente.
Centavos = Annotated[int, Field(ge=0)]


class _Modelo(BaseModel):
    # frozen: depois de validado, ninguém altera o dado no meio do fluxo.
    model_config = ConfigDict(frozen=True)


# ---------------------------------------------------------------------------
# 1. Dados vindos do servidor MCP
# ---------------------------------------------------------------------------


class PerfilCliente(_Modelo):
    id: ClienteID
    razao_social: str
    cnpj_mascarado: str
    segmento: str
    porte: Literal["ME", "EPP"]
    cliente_desde: date
    produtos: list[str]


class FatorScore(_Modelo):
    nome: str
    impacto: Literal["positivo", "neutro", "negativo"]
    detalhe: str


class ScoreInterno(_Modelo):
    client_id: ClienteID
    valor: int = Field(ge=0, le=1000)
    faixa: Literal["A", "B", "C", "D"]
    fatores: list[FatorScore]


class LimiteCredito(_Modelo):
    contratado_centavos: Centavos
    utilizado_centavos: Centavos


class CobrancasVencidas(_Modelo):
    quantidade: int = Field(ge=0)
    valor_centavos: Centavos


class MovimentoMensal(_Modelo):
    mes: Annotated[str, StringConstraints(pattern=r"^\d{4}-(0[1-9]|1[0-2])$")]
    entradas_centavos: Centavos


class ResumoRelacionamento(_Modelo):
    client_id: ClienteID
    limite_credito: LimiteCredito
    cobrancas_vencidas: CobrancasVencidas
    movimentacao_3m: list[MovimentoMensal]


class DadosCliente(_Modelo):
    """O que o agente obtém do MCP para um cliente: as três visões juntas."""

    perfil: PerfilCliente
    score: ScoreInterno
    resumo: ResumoRelacionamento


# ---------------------------------------------------------------------------
# 2. Evento de transferência (entrada do agente; não vem do MCP)
# ---------------------------------------------------------------------------


def _exigir_fuso(valor: datetime) -> datetime:
    # Horário sem fuso é ambíguo (é de Brasília? UTC?) e quebraria o cálculo do tempo de conta.
    if valor.tzinfo is None:
        raise ValueError("horário precisa ter fuso horário, ex.: 2026-12-06T14:32:00-03:00")
    return valor


HorarioComFuso = Annotated[datetime, AfterValidator(_exigir_fuso)]


class Mensagem(_Modelo):
    autor: Literal["cliente", "assistente"]
    texto: Annotated[str, StringConstraints(strip_whitespace=True, min_length=1)]
    horario: HorarioComFuso


class EventoTransferencia(_Modelo):
    """Chega ao agente quando o chat é transferido. O client_id vem da sessão do gerente."""

    client_id: ClienteID
    horario_transferencia: HorarioComFuso
    mensagens: list[Mensagem] = Field(min_length=1)


# ---------------------------------------------------------------------------
# 3. Produzido pelo agente
# ---------------------------------------------------------------------------


class Secao(StrEnum):
    """Seções da ficha cuja ordem muda conforme os alertas."""

    SCORE = "score"
    CREDITO = "credito"
    COBRANCAS = "cobrancas"
    MOVIMENTACAO = "movimentacao"


class Severidade(StrEnum):
    CRITICA = "critica"
    ALTA = "alta"
    MEDIA = "media"
    INFORMATIVA = "informativa"

    @property
    def peso(self) -> int:
        """Maior peso = mais urgente. Usado para ordenar alertas e seções."""
        return {"critica": 4, "alta": 3, "media": 2, "informativa": 1}[self.value]


class Alerta(_Modelo):
    codigo: str
    severidade: Severidade
    secao: Secao
    mensagem: str


class Indicadores(_Modelo):
    """Números derivados, calculados em código (nunca pelo LLM)."""

    data_referencia: date
    tempo_de_conta_meses: int = Field(ge=0)
    tempo_de_conta_texto: str
    limite_disponivel_centavos: int
    # None quando não há base para o cálculo (limite contratado zero, mês inicial sem entradas).
    uso_limite_percentual: float | None
    variacao_entradas_percentual: float | None
    tendencia_entradas: Literal["alta", "estavel", "queda", "indefinida"]


Tom = Literal["neutro", "positivo", "preocupado", "irritado", "urgente"]


class Interpretacao(_Modelo):
    """Leitura da conversa: o que o cliente quer e em que tom."""

    intencao: str = Field(description="o que o cliente quer resolver, em poucas palavras")
    tom: Tom = Field(description="tom predominante do cliente na conversa")
    resumo: str = Field(description="resumo da conversa em 1 a 3 frases, para o gerente")
    pontos_de_atencao: list[str] = Field(
        description="fatos da conversa que o gerente não pode deixar passar (pode ser vazio)"
    )


class Narrativa(_Modelo):
    """Texto de abertura da ficha e sugestões de abordagem para o gerente."""

    texto: str = Field(description="parágrafo curto que contextualiza o cliente para o gerente")
    sugestoes_de_abordagem: list[str] = Field(description="2 a 4 sugestões objetivas de como conduzir")


Origem = Literal["llm", "deterministico"]


class Ficha(_Modelo):
    """A Ficha de Contexto entregue ao gerente."""

    client_id: ClienteID
    gerada_em: datetime
    perfil: PerfilCliente
    score: ScoreInterno
    resumo: ResumoRelacionamento
    indicadores: Indicadores
    alertas: list[Alerta]
    ordem_secoes: list[Secao]
    interpretacao: Interpretacao
    origem_interpretacao: Origem
    narrativa: Narrativa
    origem_narrativa: Origem
    # Avisos operacionais: modo sem chave, falha do LLM, validação reprovada...
    avisos: list[str]
