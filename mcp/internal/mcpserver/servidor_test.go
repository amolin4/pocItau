package mcpserver_test

import (
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/alemolin4/pocitau/mcp/internal/mcpserver"
)

// conectar sobe o servidor e um cliente MCP reais ligados por transporte em memória.
// Assim o teste exercita o protocolo de verdade (handshake, schemas, serialização),
// e não um mock do SDK.
func conectar(t *testing.T, op mcpserver.Opcoes) *mcp.ClientSession {
	t.Helper()

	if op.Logger == nil {
		op.Logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	if op.TimeoutConsulta == 0 {
		op.TimeoutConsulta = time.Second
	}

	srv := mcpserver.New(op)
	transporteCliente, transporteServidor := mcp.NewInMemoryTransports()

	sessaoServidor, err := srv.Connect(t.Context(), transporteServidor, nil)
	if err != nil {
		t.Fatalf("conectando servidor: %v", err)
	}
	t.Cleanup(func() {
		// Erro ao fechar no fim do teste não muda o resultado; só registramos.
		if err := sessaoServidor.Close(); err != nil {
			t.Logf("fechando sessão do servidor: %v", err)
		}
	})

	cliente := mcp.NewClient(&mcp.Implementation{Name: "teste", Version: "0"}, nil)
	sessao, err := cliente.Connect(t.Context(), transporteCliente, nil)
	if err != nil {
		t.Fatalf("conectando cliente: %v", err)
	}
	t.Cleanup(func() {
		if err := sessao.Close(); err != nil {
			t.Logf("fechando sessão do cliente: %v", err)
		}
	})
	return sessao
}

func TestNew_Handshake(t *testing.T) {
	t.Parallel()

	sessao := conectar(t, mcpserver.Opcoes{Versao: "1.2.3"})

	info := sessao.InitializeResult()
	if info == nil || info.ServerInfo == nil {
		t.Fatal("handshake sem ServerInfo")
	}
	if got, want := info.ServerInfo.Name, "ficha-contexto-mcp"; got != want {
		t.Errorf("ServerInfo.Name = %q, want %q", got, want)
	}
	if got, want := info.ServerInfo.Version, "1.2.3"; got != want {
		t.Errorf("ServerInfo.Version = %q, want %q", got, want)
	}
	if info.Instructions == "" {
		t.Error("Instructions vazio: o agente precisa das orientações do servidor")
	}
}
