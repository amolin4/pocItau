// Package mcpserver é a camada de transporte: expõe os casos de uso como tools MCP.
//
// Aqui só existe tradução (entrada MCP → caso de uso → DTO de saída) e mapeamento de
// erros. Nenhuma regra de negócio mora neste pacote.
package mcpserver

import (
	"errors"
	"log/slog"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/alemolin4/pocitau/mcp/internal/consulta"
)

// nome identifica o servidor no handshake MCP.
const nome = "ficha-contexto-mcp"

// instrucoes são enviadas ao cliente no handshake e orientam o LLM do agente
// sobre o papel do servidor.
const instrucoes = `Servidor somente leitura com dados cadastrais de clientes PJ (fictícios),
usado para montar a Ficha de Contexto quando o atendimento é transferido ao gerente.
O client_id vem da sessão do gerente: nunca invente nem deduza um ID.
Os dados sensíveis já saem mascarados. Cálculos (tempo de conta, uso do limite,
variação de movimentação, alertas) são responsabilidade do agente; o score é apenas lido.`

// Opcoes reúne o que o servidor precisa para ser montado.
type Opcoes struct {
	// Consultas executa os casos de uso chamados pelas tools.
	Consultas *consulta.Servico
	Versao    string
	// TimeoutConsulta limita o tempo de cada chamada de tool.
	TimeoutConsulta time.Duration
	Logger          *slog.Logger
}

// New monta o servidor MCP com todas as tools registradas.
// Devolve o tipo concreto do SDK: quem chama decide o transporte (stdio, memória nos testes).
// Opções inválidas falham aqui, na montagem, e não na primeira chamada do agente.
func New(op Opcoes) (*mcp.Server, error) {
	if op.Consultas == nil {
		return nil, errors.New("mcpserver: Consultas é obrigatório")
	}
	if op.TimeoutConsulta <= 0 {
		return nil, errors.New("mcpserver: TimeoutConsulta deve ser positivo")
	}
	if op.Logger == nil {
		return nil, errors.New("mcpserver: Logger é obrigatório")
	}

	srv := mcp.NewServer(
		&mcp.Implementation{Name: nome, Title: "Ficha de Contexto", Version: op.Versao},
		&mcp.ServerOptions{Instructions: instrucoes, Logger: op.Logger},
	)
	registrarFerramentas(srv, op)
	return srv, nil
}
