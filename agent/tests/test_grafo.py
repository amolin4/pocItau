"""Caminhos do grafo com fonte de dados e LLM falsos (nenhuma rede, nenhum processo externo)."""

import asyncio

from ficha.grafo import AVISO_SEM_CHAVE, Dependencias, gerar_ficha
from ficha.llm import ContextoRedacao, LLMError
from ficha.mcp_cliente import FonteDadosError
from ficha.modelos import DadosCliente, Interpretacao, Mensagem, Narrativa
from tests.fabrica import ID_MERCADINHO, dados_cliente, evento


class FonteFalsa:
    def __init__(self, erro: str | None = None):
        self.erro = erro
        self.chamadas: list[str] = []

    async def buscar(self, client_id: str) -> DadosCliente:
        self.chamadas.append(client_id)
        if self.erro:
            raise FonteDadosError(self.erro)
        return dados_cliente(client_id)


INTERPRETACAO_LLM = Interpretacao(
    intencao="renegociar boletos vencidos",
    tom="irritado",
    resumo="Cliente tentou parcelar pelo app três vezes sem sucesso e está irritado.",
    pontos_de_atencao=["Vendas em queda segundo o cliente"],
)


class LLMFalso:
    """Devolve respostas prontas, ou falha, conforme o cenário do teste."""

    def __init__(self, narrativa: Narrativa | None = None, falhar: bool = False):
        self.narrativa = narrativa or Narrativa(
            texto="Cliente antigo, score 480 na faixa D, com 97,3% do limite em uso e R$ 4.850,00 vencidos.",
            sugestoes_de_abordagem=["Priorize a renegociação."],
        )
        self.falhar = falhar
        self.contextos: list[ContextoRedacao] = []

    async def interpretar(self, mensagens: list[Mensagem]) -> Interpretacao:
        if self.falhar:
            raise LLMError("tempo esgotado")
        return INTERPRETACAO_LLM

    async def redigir(self, contexto: ContextoRedacao) -> Narrativa:
        self.contextos.append(contexto)
        if self.falhar:
            raise LLMError("tempo esgotado")
        return self.narrativa


def rodar(fonte, llm):
    return asyncio.run(gerar_ficha(evento("mercadinho"), Dependencias(fonte=fonte, llm=llm)))


def test_sem_chave_gera_ficha_completa_pelo_caminho_deterministico():
    estado = rodar(FonteFalsa(), llm=None)
    ficha = estado["ficha"]

    assert ficha.client_id == ID_MERCADINHO
    assert ficha.origem_interpretacao == ficha.origem_narrativa == "deterministico"
    assert ficha.avisos == [AVISO_SEM_CHAVE]
    assert ficha.score.valor == 480
    assert ficha.alertas[0].codigo == "limite_elevado"
    assert ficha.narrativa.texto


def test_com_llm_usa_a_interpretacao_e_a_narrativa_do_llm():
    llm = LLMFalso()
    ficha = rodar(FonteFalsa(), llm)["ficha"]

    assert ficha.origem_interpretacao == ficha.origem_narrativa == "llm"
    assert ficha.interpretacao == INTERPRETACAO_LLM
    assert ficha.narrativa == llm.narrativa
    assert ficha.avisos == []
    # A redação recebe os números já calculados pelo código, nunca calcula sozinha.
    assert llm.contextos[0].indicadores.uso_limite_percentual == 97.3


def test_narrativa_com_numero_inventado_cai_no_template():
    inventada = Narrativa(
        texto="O score interno é 700 e o uso do limite é 50%.", sugestoes_de_abordagem=["x"]
    )
    estado = rodar(FonteFalsa(), LLMFalso(narrativa=inventada))
    ficha = estado["ficha"]

    assert ficha.origem_narrativa == "deterministico"
    assert ficha.narrativa != inventada
    assert "score interno 480" in ficha.narrativa.texto
    # A interpretação do LLM era válida e continua sendo usada.
    assert ficha.origem_interpretacao == "llm"
    assert any("reprovada na validação" in a for a in ficha.avisos)


def test_llm_fora_do_ar_cai_no_fallback_nos_dois_nos():
    ficha = rodar(FonteFalsa(), LLMFalso(falhar=True))["ficha"]

    assert ficha.origem_interpretacao == ficha.origem_narrativa == "deterministico"
    assert len(ficha.avisos) == 2
    assert all("LLM indisponível" in a for a in ficha.avisos)


def test_falha_no_mcp_encerra_sem_ficha_e_com_erro():
    estado = rodar(FonteFalsa(erro="get_client_profile: cliente não encontrado"), llm=None)

    assert "ficha" not in estado
    assert "não encontrado" in estado["erro"]


def test_client_id_vem_do_evento_e_nunca_do_llm():
    fonte = FonteFalsa()
    rodar(fonte, LLMFalso())
    assert fonte.chamadas == [ID_MERCADINHO]
