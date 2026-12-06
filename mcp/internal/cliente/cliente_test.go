package cliente_test

import (
	"errors"
	"testing"
	"time"

	"github.com/alemolin4/pocitau/mcp/internal/cliente"
)

// clienteValido monta um cadastro que passa em todas as regras; cada caso de teste
// quebra uma regra só, para provar que ela é verificada.
func clienteValido(t *testing.T) cliente.Cliente {
	t.Helper()

	cnpj, err := cliente.ParseCNPJ("12345678000195")
	if err != nil {
		t.Fatalf("ParseCNPJ: %v", err)
	}
	mes := func(m time.Month) time.Time { return time.Date(2026, m, 1, 0, 0, 0, 0, time.UTC) }
	return cliente.Cliente{
		ID:           "3f2b8c1e-7a4d-4e5f-9b6a-1c2d3e4f5a61",
		RazaoSocial:  "Padaria Teste Ltda",
		CNPJ:         cnpj,
		Segmento:     "Alimentação",
		Porte:        cliente.PorteME,
		ClienteDesde: time.Date(2019, 3, 12, 0, 0, 0, 0, time.UTC),
		Score: cliente.Score{
			Valor: 820,
			Faixa: cliente.FaixaA,
			Fatores: []cliente.FatorScore{
				{Nome: "pontualidade", Impacto: cliente.ImpactoPositivo, Detalhe: "sem atrasos"},
			},
		},
		Produtos:       []string{"conta_pj"},
		LimiteCredito:  cliente.LimiteCredito{Contratado: 5_000_000, Utilizado: 1_200_000},
		Movimentacao3M: []cliente.MovimentoMensal{{Mes: mes(9)}, {Mes: mes(10)}, {Mes: mes(11)}},
	}
}

func TestCliente_Validar(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		alterar func(*cliente.Cliente)
		wantErr error
	}{
		{name: "cadastro valido", alterar: func(*cliente.Cliente) {}},
		{name: "id invalido", alterar: func(c *cliente.Cliente) { c.ID = "CLI-001" }, wantErr: cliente.ErrDadosInvalidos},
		{name: "razao social vazia", alterar: func(c *cliente.Cliente) { c.RazaoSocial = " " }, wantErr: cliente.ErrDadosInvalidos},
		{name: "cnpj vazio", alterar: func(c *cliente.Cliente) { c.CNPJ = cliente.CNPJ{} }, wantErr: cliente.ErrDadosInvalidos},
		{name: "porte desconhecido", alterar: func(c *cliente.Cliente) { c.Porte = "GRANDE" }, wantErr: cliente.ErrDadosInvalidos},
		{name: "cliente desde vazio", alterar: func(c *cliente.Cliente) { c.ClienteDesde = time.Time{} }, wantErr: cliente.ErrDadosInvalidos},
		{name: "score acima do maximo", alterar: func(c *cliente.Cliente) { c.Score.Valor = 1001 }, wantErr: cliente.ErrDadosInvalidos},
		{name: "faixa desconhecida", alterar: func(c *cliente.Cliente) { c.Score.Faixa = "E" }, wantErr: cliente.ErrDadosInvalidos},
		{
			name:    "impacto desconhecido",
			alterar: func(c *cliente.Cliente) { c.Score.Fatores[0].Impacto = "muito_bom" },
			wantErr: cliente.ErrDadosInvalidos,
		},
		{name: "limite negativo", alterar: func(c *cliente.Cliente) { c.LimiteCredito.Utilizado = -1 }, wantErr: cliente.ErrDadosInvalidos},
		{
			name:    "cobrancas com valor sem quantidade",
			alterar: func(c *cliente.Cliente) { c.CobrancasVencidas.Valor = 100 },
			wantErr: cliente.ErrDadosInvalidos,
		},
		{
			name: "movimentacao fora de ordem",
			alterar: func(c *cliente.Cliente) {
				c.Movimentacao3M[0], c.Movimentacao3M[1] = c.Movimentacao3M[1], c.Movimentacao3M[0]
			},
			wantErr: cliente.ErrDadosInvalidos,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c := clienteValido(t)
			tt.alterar(&c)
			if err := c.Validar(); !errors.Is(err, tt.wantErr) {
				t.Errorf("Validar() erro = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestCliente_Clonar_NaoCompartilhaSlices(t *testing.T) {
	t.Parallel()

	original := clienteValido(t)
	copia := original.Clonar()

	copia.Produtos[0] = "alterado"
	copia.Score.Fatores[0].Nome = "alterado"
	copia.Movimentacao3M[0].Entradas = 999

	if original.Produtos[0] == "alterado" {
		t.Error("Clonar compartilha Produtos com o original")
	}
	if original.Score.Fatores[0].Nome == "alterado" {
		t.Error("Clonar compartilha Score.Fatores com o original")
	}
	if original.Movimentacao3M[0].Entradas == 999 {
		t.Error("Clonar compartilha Movimentacao3M com o original")
	}
}
