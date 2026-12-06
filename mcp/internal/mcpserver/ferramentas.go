package mcpserver

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/alemolin4/pocitau/mcp/internal/cliente"
)

// Mensagens de erro devolvidas ao agente. São estáveis e seguras: nunca carregam
// detalhe interno (texto de erro de banco, caminho de arquivo, dado sensível).
var (
	errIDInvalido    = errors.New("client_id inválido: informe o UUID v4, em minúsculas, que veio da sessão do gerente")
	errNaoEncontrado = errors.New("cliente não encontrado para o client_id informado")
	errTempoEsgotado = errors.New("a consulta excedeu o tempo limite; tente novamente")
	errCancelada     = errors.New("a consulta foi cancelada")
	errInterno       = errors.New("erro interno ao consultar o cliente")
)

// registrarFerramentas publica as três tools de consulta.
func registrarFerramentas(srv *mcp.Server, op Opcoes) {
	adicionarConsulta(srv, op, &mcp.Tool{
		Name:  "get_client_profile",
		Title: "Perfil cadastral do cliente",
		Description: "Retorna os dados cadastrais do cliente PJ: razão social, CNPJ mascarado, " +
			"segmento, porte, data de início do relacionamento e produtos contratados. " +
			"Use para identificar o cliente no início da Ficha de Contexto.",
	}, op.Consultas.Perfil, novoPerfilSaida)

	adicionarConsulta(srv, op, &mcp.Tool{
		Name:  "get_client_score",
		Title: "Score interno do cliente",
		Description: "Retorna o score interno do cliente (valor de 0 a 1000 e faixa de A a D) e os fatores " +
			"que o explicam. O score vem do cadastro e deve ser apresentado como está, nunca recalculado.",
	}, op.Consultas.Score, novoScoreSaida)

	adicionarConsulta(srv, op, &mcp.Tool{
		Name:  "get_relationship_summary",
		Title: "Resumo financeiro do relacionamento",
		Description: "Retorna limite de crédito (contratado e utilizado), cobranças vencidas e as entradas dos " +
			"últimos três meses. Valores em centavos de real. O percentual de uso do limite e a variação " +
			"da movimentação devem ser calculados por quem consome.",
	}, op.Consultas.ResumoRelacionamento, novoResumoSaida)
}

// adicionarConsulta registra uma tool de consulta por ID de cliente.
//
// É genérica porque as três tools têm o mesmo fluxo (timeout, consulta, tradução de
// erro, log de auditoria) e só mudam o caso de uso chamado (consultar) e o DTO de
// saída (converter). Assim a política fica num lugar só.
func adicionarConsulta[V, Out any](
	srv *mcp.Server,
	op Opcoes,
	ferramenta *mcp.Tool,
	consultar func(context.Context, string) (V, error),
	converter func(V) Out,
) {
	ferramenta.Annotations = anotacoesSomenteLeitura(ferramenta.Title)

	mcp.AddTool(srv, ferramenta, func(ctx context.Context, _ *mcp.CallToolRequest, in entradaCliente) (*mcp.CallToolResult, Out, error) {
		var vazio Out
		inicio := time.Now()

		ctx, cancel := context.WithTimeout(ctx, op.TimeoutConsulta)
		defer cancel()

		v, err := consultar(ctx, in.ClientID)
		resultado, errSeguro := traduzirErro(err)
		registrarAuditoria(ctx, op.Logger, ferramenta.Name, in.ClientID, resultado, time.Since(inicio), err)
		if errSeguro != nil {
			// Erro devolvido pelo handler vira resultado com isError=true: o agente
			// recebe a mensagem e decide o que fazer, a sessão MCP continua de pé.
			return nil, vazio, errSeguro
		}
		// Result nil: o SDK preenche StructuredContent e o texto JSON a partir do DTO.
		return nil, converter(v), nil
	})
}

// anotacoesSomenteLeitura informa ao cliente MCP que a tool não altera nada,
// é idempotente e só acessa um domínio fechado (o cadastro), não a internet.
func anotacoesSomenteLeitura(titulo string) *mcp.ToolAnnotations {
	mundoAberto := false
	return &mcp.ToolAnnotations{
		Title:          titulo,
		ReadOnlyHint:   true,
		IdempotentHint: true,
		OpenWorldHint:  &mundoAberto,
	}
}

// resultado classifica a chamada no log de auditoria.
type resultado string

const (
	resultadoOK            resultado = "ok"
	resultadoIDInvalido    resultado = "id_invalido"
	resultadoNaoEncontrado resultado = "nao_encontrado"
	resultadoTempoEsgotado resultado = "tempo_esgotado"
	resultadoCancelado     resultado = "cancelado"
	resultadoErroInterno   resultado = "erro_interno"
)

// traduzirErro converte o erro interno numa mensagem segura para o agente.
// errors.Is percorre a cadeia de %w, então o erro pode vir embrulhado de qualquer camada.
func traduzirErro(err error) (resultado, error) {
	switch {
	case err == nil:
		return resultadoOK, nil
	case errors.Is(err, cliente.ErrIDInvalido):
		return resultadoIDInvalido, errIDInvalido
	case errors.Is(err, cliente.ErrNaoEncontrado):
		return resultadoNaoEncontrado, errNaoEncontrado
	case errors.Is(err, context.DeadlineExceeded):
		return resultadoTempoEsgotado, errTempoEsgotado
	case errors.Is(err, context.Canceled):
		return resultadoCancelado, errCancelada
	default:
		return resultadoErroInterno, errInterno
	}
}

// registrarAuditoria grava UMA linha por chamada: qual tool, qual cliente, resultado
// e duração. Num banco, saber quem consultou qual cliente é exigência (LGPD).
// É o único ponto que loga o erro: as camadas internas só o devolvem.
func registrarAuditoria(ctx context.Context, logger *slog.Logger, tool, clientID string, res resultado, duracao time.Duration, err error) {
	atributos := []slog.Attr{
		slog.String("tool", tool),
		slog.String("resultado", string(res)),
		slog.Int64("duracao_ms", duracao.Milliseconds()),
	}
	// ID inválido não é logado: pode ser qualquer texto, até um dado sensível digitado por engano.
	if res != resultadoIDInvalido {
		atributos = append(atributos, slog.String("client_id", clientID))
	}

	nivel := slog.LevelInfo
	switch res {
	case resultadoErroInterno:
		nivel = slog.LevelError
		atributos = append(atributos, slog.String("erro", err.Error()))
	case resultadoTempoEsgotado, resultadoCancelado:
		nivel = slog.LevelWarn
	}
	logger.LogAttrs(ctx, nivel, "consulta de cliente", atributos...)
}
