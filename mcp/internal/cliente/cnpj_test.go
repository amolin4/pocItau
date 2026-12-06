package cliente_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/alemolin4/pocitau/mcp/internal/cliente"
)

func TestParseCNPJ(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		entrada       string
		wantMascarado string
		wantErr       error
	}{
		{name: "numerico sem pontuacao", entrada: "12345678000195", wantMascarado: "**.***.678/0001-**"},
		{name: "numerico com pontuacao", entrada: "12.345.678/0001-95", wantMascarado: "**.***.678/0001-**"},
		// Exemplo oficial da Receita Federal para o CNPJ alfanumérico.
		{name: "alfanumerico oficial", entrada: "12.ABC.345/01DE-35", wantMascarado: "**.***.345/01DE-**"},
		{name: "alfanumerico em minusculas", entrada: "12abc34501de35", wantMascarado: "**.***.345/01DE-**"},
		{name: "dv errado", entrada: "12345678000196", wantErr: cliente.ErrCNPJInvalido},
		{name: "curto", entrada: "1234567800019", wantErr: cliente.ErrCNPJInvalido},
		{name: "vazio", entrada: "", wantErr: cliente.ErrCNPJInvalido},
		{name: "todos iguais", entrada: "00000000000000", wantErr: cliente.ErrCNPJInvalido},
		{name: "dv com letra", entrada: "12ABC34501DEA5", wantErr: cliente.ErrCNPJInvalido},
		{name: "caractere especial", entrada: "12#45678000195", wantErr: cliente.ErrCNPJInvalido},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := cliente.ParseCNPJ(tt.entrada)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ParseCNPJ(%q) erro = %v, want %v", tt.entrada, err, tt.wantErr)
			}
			if got.Mascarado() != tt.wantMascarado {
				t.Errorf("Mascarado() = %q, want %q", got.Mascarado(), tt.wantMascarado)
			}
		})
	}
}

// TestCNPJ_NuncaVazaCompleto garante a defesa em profundidade: toda forma comum de
// imprimir, serializar ou logar o CNPJ (sozinho ou dentro do Cliente) sai mascarada.
func TestCNPJ_NuncaVazaCompleto(t *testing.T) {
	t.Parallel()

	const completo = "12345678000195"
	cnpj, err := cliente.ParseCNPJ(completo)
	if err != nil {
		t.Fatalf("ParseCNPJ: %v", err)
	}
	c := cliente.Cliente{RazaoSocial: "Teste", CNPJ: cnpj}

	jsonCNPJ, err := json.Marshal(cnpj)
	if err != nil {
		t.Fatalf("json.Marshal(cnpj): %v", err)
	}
	jsonCliente, err := json.Marshal(c)
	if err != nil {
		t.Fatalf("json.Marshal(cliente): %v", err)
	}
	var log bytes.Buffer
	slog.New(slog.NewJSONHandler(&log, nil)).Info("teste", "cnpj", cnpj, "cliente", c)

	saidas := map[string]string{
		"%v":           fmt.Sprintf("%v", cnpj),
		"%s":           fmt.Sprintf("%s", cnpj),
		"%+v":          fmt.Sprintf("%+v", cnpj),
		"%#v":          fmt.Sprintf("%#v", cnpj),
		"%+v cliente":  fmt.Sprintf("%+v", c),
		"json cnpj":    string(jsonCNPJ),
		"json cliente": string(jsonCliente),
		"slog":         log.String(),
	}
	for forma, saida := range saidas {
		if strings.Contains(saida, completo) {
			t.Errorf("%s vazou o CNPJ completo: %s", forma, saida)
		}
	}
}
