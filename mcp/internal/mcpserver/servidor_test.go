package mcpserver_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/alemolin4/pocitau/mcp/internal/cliente"
	"github.com/alemolin4/pocitau/mcp/internal/consulta"
	"github.com/alemolin4/pocitau/mcp/internal/mcpserver"
	"github.com/alemolin4/pocitau/mcp/internal/memoria"
)

const (
	idPadaria    = "3f2b8c1e-7a4d-4e5f-9b6a-1c2d3e4f5a61"
	idTech       = "8d1e4a7c-2b3f-4c6d-a5e9-0f7b1d2c3e84"
	idMercadinho = "c5a9e2d0-6f18-4b73-8e4a-9d0c1b2a3f57"
)

var (
	todosOsIDs   = []string{idPadaria, idTech, idMercadinho}
	todasAsTools = []string{"get_client_profile", "get_client_score", "get_relationship_summary"}
)

// repoFunc adapta uma função ao consulta.Repositorio, para simular falhas da fonte de dados.
type repoFunc func(context.Context, cliente.ID) (cliente.Cliente, error)

func (f repoFunc) BuscarPorID(ctx context.Context, id cliente.ID) (cliente.Cliente, error) {
	return f(ctx, id)
}

func loggerDescartado() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func repoPadrao(t *testing.T) consulta.Repositorio {
	t.Helper()
	repo, err := memoria.NewPadrao()
	if err != nil {
		t.Fatalf("NewPadrao: %v", err)
	}
	return repo
}

// conectar sobe o servidor e um cliente MCP reais ligados por transporte em memória.
// Assim o teste exercita o protocolo de verdade (handshake, schemas, serialização),
// e não um mock do SDK.
func conectar(t *testing.T, repo consulta.Repositorio, timeout time.Duration) *mcp.ClientSession {
	t.Helper()

	srv, err := mcpserver.New(mcpserver.Opcoes{
		Consultas:       consulta.New(repo),
		Versao:          "1.2.3",
		TimeoutConsulta: timeout,
		Logger:          loggerDescartado(),
	})
	if err != nil {
		t.Fatalf("mcpserver.New: %v", err)
	}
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

// chamar executa a tool e devolve o resultado bruto.
func chamar(t *testing.T, sessao *mcp.ClientSession, tool, clientID string) *mcp.CallToolResult {
	t.Helper()
	res, err := sessao.CallTool(t.Context(), &mcp.CallToolParams{
		Name:      tool,
		Arguments: map[string]any{"client_id": clientID},
	})
	if err != nil {
		t.Fatalf("CallTool(%s): erro de protocolo: %v", tool, err)
	}
	return res
}

// estruturado decodifica o StructuredContent no DTO esperado pelo teste.
func estruturado[T any](t *testing.T, res *mcp.CallToolResult) T {
	t.Helper()
	if res.IsError {
		t.Fatalf("tool devolveu erro: %s", textoDe(t, res))
	}
	bruto, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatalf("json.Marshal(StructuredContent): %v", err)
	}
	var v T
	if err := json.Unmarshal(bruto, &v); err != nil {
		t.Fatalf("json.Unmarshal(%s): %v", bruto, err)
	}
	return v
}

func textoDe(t *testing.T, res *mcp.CallToolResult) string {
	t.Helper()
	if len(res.Content) == 0 {
		t.Fatal("resultado sem Content")
	}
	texto, ok := res.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("Content[0] é %T, want *mcp.TextContent", res.Content[0])
	}
	return texto.Text
}

func TestNew_OpcoesInvalidas(t *testing.T) {
	t.Parallel()

	valida := mcpserver.Opcoes{
		Consultas:       consulta.New(repoPadrao(t)),
		TimeoutConsulta: time.Second,
		Logger:          loggerDescartado(),
	}
	tests := []struct {
		name    string
		alterar func(*mcpserver.Opcoes)
	}{
		{name: "sem consultas", alterar: func(o *mcpserver.Opcoes) { o.Consultas = nil }},
		{name: "timeout zero", alterar: func(o *mcpserver.Opcoes) { o.TimeoutConsulta = 0 }},
		{name: "sem logger", alterar: func(o *mcpserver.Opcoes) { o.Logger = nil }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			op := valida
			tt.alterar(&op)
			if _, err := mcpserver.New(op); err == nil {
				t.Error("New() sem erro, want erro")
			}
		})
	}
}

func TestNew_Handshake(t *testing.T) {
	t.Parallel()

	info := conectar(t, repoPadrao(t), time.Second).InitializeResult()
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

// TestListTools confere o contrato publicado: as três tools, somente leitura,
// com schema de entrada exigindo client_id e schema de saída declarado.
func TestListTools(t *testing.T) {
	t.Parallel()

	res, err := conectar(t, repoPadrao(t), time.Second).ListTools(t.Context(), nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}

	var nomes []string
	for _, tool := range res.Tools {
		nomes = append(nomes, tool.Name)

		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("%s: ReadOnlyHint deveria ser true", tool.Name)
		}
		if tool.Description == "" {
			t.Errorf("%s: sem descrição", tool.Name)
		}
		if tool.OutputSchema == nil {
			t.Errorf("%s: sem schema de saída", tool.Name)
		}
		schema, err := json.Marshal(tool.InputSchema)
		if err != nil {
			t.Fatalf("json.Marshal(InputSchema): %v", err)
		}
		var entrada struct {
			Required []string `json:"required"`
		}
		if err := json.Unmarshal(schema, &entrada); err != nil {
			t.Fatalf("json.Unmarshal(InputSchema): %v", err)
		}
		if !slices.Equal(entrada.Required, []string{"client_id"}) {
			t.Errorf("%s: required = %v, want [client_id]", tool.Name, entrada.Required)
		}
	}
	slices.Sort(nomes)
	want := slices.Sorted(slices.Values(todasAsTools))
	if !slices.Equal(nomes, want) {
		t.Errorf("tools = %v, want %v", nomes, want)
	}
}

func TestGetClientProfile(t *testing.T) {
	t.Parallel()

	sessao := conectar(t, repoPadrao(t), time.Second)

	// O perfil expõe exatamente estes campos e nada mais (nem score, nem limite...).
	campos := estruturado[map[string]any](t, chamar(t, sessao, "get_client_profile", idPadaria))
	wantCampos := []string{"cliente_desde", "cnpj_mascarado", "id", "porte", "produtos", "razao_social", "segmento"}
	if got := slices.Sorted(maps.Keys(campos)); !slices.Equal(got, wantCampos) {
		t.Errorf("campos = %v, want %v", got, wantCampos)
	}

	type perfil struct {
		ID            string   `json:"id"`
		RazaoSocial   string   `json:"razao_social"`
		CNPJMascarado string   `json:"cnpj_mascarado"`
		Segmento      string   `json:"segmento"`
		Porte         string   `json:"porte"`
		ClienteDesde  string   `json:"cliente_desde"`
		Produtos      []string `json:"produtos"`
	}
	got := estruturado[perfil](t, chamar(t, sessao, "get_client_profile", idPadaria))
	want := perfil{
		ID:            idPadaria,
		RazaoSocial:   "Padaria Pão Quente Ltda",
		CNPJMascarado: "**.***.678/0001-**",
		Segmento:      "Alimentação",
		Porte:         "EPP",
		ClienteDesde:  "2019-03-12",
		Produtos:      []string{"conta_pj", "pix_cobranca", "boleto", "capital_de_giro"},
	}
	if got.ID != want.ID || got.RazaoSocial != want.RazaoSocial || got.CNPJMascarado != want.CNPJMascarado ||
		got.Segmento != want.Segmento || got.Porte != want.Porte || got.ClienteDesde != want.ClienteDesde ||
		!slices.Equal(got.Produtos, want.Produtos) {
		t.Errorf("perfil = %+v, want %+v", got, want)
	}
}

func TestGetClientScore(t *testing.T) {
	t.Parallel()

	type score struct {
		ClientID string `json:"client_id"`
		Valor    int    `json:"valor"`
		Faixa    string `json:"faixa"`
		Fatores  []struct {
			Nome    string `json:"nome"`
			Impacto string `json:"impacto"`
			Detalhe string `json:"detalhe"`
		} `json:"fatores"`
	}

	got := estruturado[score](t, chamar(t, conectar(t, repoPadrao(t), time.Second), "get_client_score", idMercadinho))
	if got.ClientID != idMercadinho || got.Valor != 480 || got.Faixa != "D" {
		t.Errorf("score = %d/%s (%s), want 480/D (%s)", got.Valor, got.Faixa, got.ClientID, idMercadinho)
	}
	if len(got.Fatores) == 0 {
		t.Fatal("score sem fatores")
	}
	for _, f := range got.Fatores {
		if f.Nome == "" || f.Detalhe == "" || !slices.Contains([]string{"positivo", "neutro", "negativo"}, f.Impacto) {
			t.Errorf("fator inválido: %+v", f)
		}
	}
}

func TestGetRelationshipSummary(t *testing.T) {
	t.Parallel()

	type resumo struct {
		ClientID      string `json:"client_id"`
		LimiteCredito struct {
			ContratadoCentavos int64 `json:"contratado_centavos"`
			UtilizadoCentavos  int64 `json:"utilizado_centavos"`
		} `json:"limite_credito"`
		CobrancasVencidas struct {
			Quantidade    int   `json:"quantidade"`
			ValorCentavos int64 `json:"valor_centavos"`
		} `json:"cobrancas_vencidas"`
		Movimentacao3M []struct {
			Mes              string `json:"mes"`
			EntradasCentavos int64  `json:"entradas_centavos"`
		} `json:"movimentacao_3m"`
	}

	got := estruturado[resumo](t, chamar(t, conectar(t, repoPadrao(t), time.Second), "get_relationship_summary", idMercadinho))
	if got.LimiteCredito.ContratadoCentavos != 3_000_000 || got.LimiteCredito.UtilizadoCentavos != 2_920_000 {
		t.Errorf("limite = %+v, want 2920000/3000000", got.LimiteCredito)
	}
	if got.CobrancasVencidas.Quantidade != 3 || got.CobrancasVencidas.ValorCentavos != 485_000 {
		t.Errorf("cobranças = %+v, want 3/485000", got.CobrancasVencidas)
	}
	wantMeses := []string{"2026-09", "2026-10", "2026-11"}
	wantEntradas := []int64{3_800_000, 3_050_000, 2_470_000}
	if len(got.Movimentacao3M) != len(wantMeses) {
		t.Fatalf("len(movimentacao_3m) = %d, want %d", len(got.Movimentacao3M), len(wantMeses))
	}
	for i, m := range got.Movimentacao3M {
		if m.Mes != wantMeses[i] || m.EntradasCentavos != wantEntradas[i] {
			t.Errorf("movimentacao_3m[%d] = %+v, want %s/%d", i, m, wantMeses[i], wantEntradas[i])
		}
	}
}

// TestNenhumaToolVazaCNPJCompleto é o teste de segurança principal: em nenhuma
// combinação de tool e cliente o CNPJ completo aparece em qualquer byte da resposta.
func TestNenhumaToolVazaCNPJCompleto(t *testing.T) {
	t.Parallel()

	cnpjsCompletos := []string{
		"12345678000195", "12.345.678/0001-95",
		"23456789000195", "23.456.789/0001-95",
		"34567890000130", "34.567.890/0001-30",
	}
	sessao := conectar(t, repoPadrao(t), time.Second)

	for _, tool := range todasAsTools {
		for _, id := range todosOsIDs {
			res := chamar(t, sessao, tool, id)
			if res.IsError {
				t.Fatalf("%s(%s) devolveu erro: %s", tool, id, textoDe(t, res))
			}
			bruto, err := json.Marshal(res)
			if err != nil {
				t.Fatalf("json.Marshal: %v", err)
			}
			for _, cnpj := range cnpjsCompletos {
				if strings.Contains(string(bruto), cnpj) {
					t.Errorf("%s(%s) vazou o CNPJ completo %s", tool, id, cnpj)
				}
			}
		}
	}
}

// TestErros garante que falhas viram erro de tool (isError) com mensagem segura,
// para todas as tools, sem derrubar a sessão nem vazar detalhe interno.
func TestErros(t *testing.T) {
	t.Parallel()

	const segredoInterno = "senha=123 host=db-interno"
	falhaInterna := repoFunc(func(context.Context, cliente.ID) (cliente.Cliente, error) {
		return cliente.Cliente{}, errors.New(segredoInterno)
	})
	// lento só responde quando o contexto expira: força o timeout configurado.
	lento := repoFunc(func(ctx context.Context, _ cliente.ID) (cliente.Cliente, error) {
		<-ctx.Done()
		return cliente.Cliente{}, ctx.Err()
	})

	tests := []struct {
		name      string
		repo      consulta.Repositorio
		clientID  string
		wantTexto string
	}{
		{name: "id invalido", repo: repoPadrao(t), clientID: "CLI-001", wantTexto: "client_id inválido"},
		{name: "id em maiusculas", repo: repoPadrao(t), clientID: strings.ToUpper(idPadaria), wantTexto: "client_id inválido"},
		{name: "cliente inexistente", repo: repoPadrao(t), clientID: "00000000-0000-4000-8000-000000000000", wantTexto: "não encontrado"},
		{name: "falha interna", repo: falhaInterna, clientID: idPadaria, wantTexto: "erro interno"},
		{name: "tempo esgotado", repo: lento, clientID: idPadaria, wantTexto: "tempo limite"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			sessao := conectar(t, tt.repo, 20*time.Millisecond)
			for _, tool := range todasAsTools {
				res := chamar(t, sessao, tool, tt.clientID)
				if !res.IsError {
					t.Fatalf("%s: IsError = false, want true", tool)
				}
				texto := textoDe(t, res)
				if !strings.Contains(texto, tt.wantTexto) {
					t.Errorf("%s: mensagem = %q, want conter %q", tool, texto, tt.wantTexto)
				}
				if strings.Contains(texto, segredoInterno) {
					t.Errorf("%s: mensagem vazou detalhe interno: %q", tool, texto)
				}
			}
		})
	}
}
