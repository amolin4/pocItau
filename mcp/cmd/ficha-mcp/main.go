// Comando ficha-mcp sobe o servidor MCP da Ficha de Contexto via stdio.
//
// O main é fino de propósito: lê a config, monta as dependências de baixo para cima
// e roda. Toda regra fica em internal/.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/alemolin4/pocitau/mcp/internal/config"
	"github.com/alemolin4/pocitau/mcp/internal/consulta"
	"github.com/alemolin4/pocitau/mcp/internal/mcpserver"
	"github.com/alemolin4/pocitau/mcp/internal/memoria"
)

// versao é sobrescrita no build: go build -ldflags "-X main.versao=1.2.3".
var versao = "dev"

func main() {
	if err := run(context.Background(), os.Getenv, os.Stderr); err != nil {
		// Único ponto que loga o erro final (regra: logar OU devolver, nunca os dois).
		fmt.Fprintf(os.Stderr, "ficha-mcp: %v\n", err)
		os.Exit(1)
	}
}

// run separa a lógica do main para poder ser testada sem os.Exit.
func run(ctx context.Context, getenv func(string) string, stderr io.Writer) error {
	// Ctrl+C ou SIGTERM cancelam o contexto e o servidor encerra de forma limpa.
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Carregar(getenv)
	if err != nil {
		return fmt.Errorf("carregando config: %w", err)
	}

	// No stdio o stdout é exclusivo do protocolo MCP: qualquer log nele corromperia
	// as mensagens. Por isso o logger escreve no stderr.
	logger := slog.New(slog.NewJSONHandler(stderr, &slog.HandlerOptions{Level: cfg.NivelLog}))

	// Montagem de baixo para cima: dados → casos de uso → transporte.
	// Para usar um banco, só a linha do repositório muda.
	repo, err := memoria.NewPadrao()
	if err != nil {
		return fmt.Errorf("carregando clientes: %w", err)
	}
	srv, err := mcpserver.New(mcpserver.Opcoes{
		Consultas:       consulta.New(repo),
		Versao:          versao,
		TimeoutConsulta: cfg.TimeoutConsulta,
		Logger:          logger,
	})
	if err != nil {
		return fmt.Errorf("montando servidor: %w", err)
	}

	logger.Info("servidor iniciado", "versao", versao, "timeout_consulta", cfg.TimeoutConsulta.String())
	err = srv.Run(ctx, &mcp.StdioTransport{})
	// Encerramentos esperados não são falha: sinal (context.Canceled) ou o agente
	// fechando o stdin ao terminar (io.EOF).
	encerramentoNormal := errors.Is(err, context.Canceled) || errors.Is(err, io.EOF)
	if err != nil && !encerramentoNormal {
		return fmt.Errorf("executando servidor mcp: %w", err)
	}
	logger.Info("servidor encerrado")
	return nil
}
