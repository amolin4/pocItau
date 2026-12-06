package memoria_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/alemolin4/pocitau/mcp/internal/cliente"
	"github.com/alemolin4/pocitau/mcp/internal/memoria"
)

const (
	idPadaria    cliente.ID = "3f2b8c1e-7a4d-4e5f-9b6a-1c2d3e4f5a61"
	idTech       cliente.ID = "8d1e4a7c-2b3f-4c6d-a5e9-0f7b1d2c3e84"
	idMercadinho cliente.ID = "c5a9e2d0-6f18-4b73-8e4a-9d0c1b2a3f57"
)

func repositorioPadrao(t *testing.T) *memoria.Repositorio {
	t.Helper()
	repo, err := memoria.NewPadrao()
	if err != nil {
		t.Fatalf("NewPadrao: %v", err)
	}
	return repo
}

// TestNewPadrao_DadosCombinados confere os dados embutidos contra a tabela
// combinada dos três clientes de teste.
func TestNewPadrao_DadosCombinados(t *testing.T) {
	t.Parallel()

	tests := []struct {
		id                    cliente.ID
		razaoSocial           string
		desde                 string
		score                 int
		faixa                 cliente.Faixa
		utilizado, contratado cliente.Centavos
		qtdVencidas           int
		valorVencidas         cliente.Centavos
		entradasSetOutNov     [3]cliente.Centavos
	}{
		{
			id: idPadaria, razaoSocial: "Padaria Pão Quente Ltda", desde: "2019-03-12",
			score: 820, faixa: cliente.FaixaA, utilizado: 1_200_000, contratado: 5_000_000,
			entradasSetOutNov: [3]cliente.Centavos{4_120_000, 4_380_000, 4_250_000},
		},
		{
			id: idTech, razaoSocial: "Tech Soluções Digitais Ltda", desde: "2025-04-10",
			score: 640, faixa: cliente.FaixaB, utilizado: 1_500_000, contratado: 2_000_000,
			entradasSetOutNov: [3]cliente.Centavos{1_800_000, 2_450_000, 3_100_000},
		},
		{
			id: idMercadinho, razaoSocial: "Mercadinho Bom Preço Ltda", desde: "2016-01-05",
			score: 480, faixa: cliente.FaixaD, utilizado: 2_920_000, contratado: 3_000_000,
			qtdVencidas: 3, valorVencidas: 485_000,
			entradasSetOutNov: [3]cliente.Centavos{3_800_000, 3_050_000, 2_470_000},
		},
	}

	repo := repositorioPadrao(t)
	for _, tt := range tests {
		t.Run(tt.razaoSocial, func(t *testing.T) {
			t.Parallel()

			c, err := repo.BuscarPorID(t.Context(), tt.id)
			if err != nil {
				t.Fatalf("BuscarPorID: %v", err)
			}
			if c.RazaoSocial != tt.razaoSocial {
				t.Errorf("RazaoSocial = %q, want %q", c.RazaoSocial, tt.razaoSocial)
			}
			if got := c.ClienteDesde.Format("2006-01-02"); got != tt.desde {
				t.Errorf("ClienteDesde = %s, want %s", got, tt.desde)
			}
			if c.Score.Valor != tt.score || c.Score.Faixa != tt.faixa {
				t.Errorf("Score = %d/%s, want %d/%s", c.Score.Valor, c.Score.Faixa, tt.score, tt.faixa)
			}
			if c.LimiteCredito.Utilizado != tt.utilizado || c.LimiteCredito.Contratado != tt.contratado {
				t.Errorf("Limite = %d/%d, want %d/%d",
					c.LimiteCredito.Utilizado, c.LimiteCredito.Contratado, tt.utilizado, tt.contratado)
			}
			if c.CobrancasVencidas.Quantidade != tt.qtdVencidas || c.CobrancasVencidas.Valor != tt.valorVencidas {
				t.Errorf("CobrancasVencidas = %+v, want %d/%d", c.CobrancasVencidas, tt.qtdVencidas, tt.valorVencidas)
			}
			if len(c.Movimentacao3M) != 3 {
				t.Fatalf("len(Movimentacao3M) = %d, want 3", len(c.Movimentacao3M))
			}
			for i, mes := range []string{"2026-09", "2026-10", "2026-11"} {
				m := c.Movimentacao3M[i]
				if m.Mes.Format("2006-01") != mes || m.Entradas != tt.entradasSetOutNov[i] {
					t.Errorf("Movimentacao3M[%d] = %s/%d, want %s/%d",
						i, m.Mes.Format("2006-01"), m.Entradas, mes, tt.entradasSetOutNov[i])
				}
			}
		})
	}
}

func TestBuscarPorID_Erros(t *testing.T) {
	t.Parallel()

	repo := repositorioPadrao(t)
	cancelado, cancelar := context.WithCancel(t.Context())
	cancelar()

	tests := []struct {
		name    string
		ctx     context.Context
		id      cliente.ID
		wantErr error
	}{
		{name: "id inexistente", ctx: t.Context(), id: "00000000-0000-4000-8000-000000000000", wantErr: cliente.ErrNaoEncontrado},
		{name: "contexto cancelado", ctx: cancelado, id: idPadaria, wantErr: context.Canceled},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if _, err := repo.BuscarPorID(tt.ctx, tt.id); !errors.Is(err, tt.wantErr) {
				t.Errorf("BuscarPorID erro = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

// TestBuscarPorID_DevolveCopia prova que quem consome não altera o dado guardado.
func TestBuscarPorID_DevolveCopia(t *testing.T) {
	t.Parallel()

	repo := repositorioPadrao(t)
	primeira, err := repo.BuscarPorID(t.Context(), idPadaria)
	if err != nil {
		t.Fatalf("BuscarPorID: %v", err)
	}
	primeira.Produtos[0] = "alterado"

	segunda, err := repo.BuscarPorID(t.Context(), idPadaria)
	if err != nil {
		t.Fatalf("BuscarPorID: %v", err)
	}
	if segunda.Produtos[0] == "alterado" {
		t.Error("alteração na cópia devolvida vazou para o repositório")
	}
}

func TestNew_DadosInvalidos(t *testing.T) {
	t.Parallel()

	// valido é um cadastro mínimo correto; cada caso troca um trecho para quebrá-lo.
	const valido = `[{"id":"3f2b8c1e-7a4d-4e5f-9b6a-1c2d3e4f5a61","razao_social":"X","cnpj":"12345678000195",
"segmento":"Varejo","porte":"ME","cliente_desde":"2020-01-01","score_interno":{"valor":500,"faixa":"C","fatores":[]},
"produtos":[],"limite_credito":{"contratado_centavos":0,"utilizado_centavos":0},
"cobrancas_vencidas":{"quantidade":0,"valor_centavos":0},"movimentacao_3m":[{"mes":"2026-09","entradas_centavos":1}]}]`

	if _, err := memoria.New([]byte(valido)); err != nil {
		t.Fatalf("cadastro base deveria ser válido: %v", err)
	}

	tests := []struct {
		name    string
		dados   string
		wantErr error
	}{
		{name: "json quebrado", dados: `[{`},
		{name: "campo desconhecido", dados: strings.Replace(valido, `"segmento"`, `"segmentoo"`, 1)},
		{name: "cnpj invalido", dados: strings.Replace(valido, "12345678000195", "12345678000196", 1), wantErr: cliente.ErrCNPJInvalido},
		{name: "id invalido", dados: strings.Replace(valido, "3f2b8c1e-7a4d-4e5f", "3F2B8C1E-7A4D-4E5F", 1), wantErr: cliente.ErrIDInvalido},
		{name: "data invalida", dados: strings.Replace(valido, "2020-01-01", "01/01/2020", 1)},
		{name: "mes invalido", dados: strings.Replace(valido, `"2026-09"`, `"set/2026"`, 1)},
		{name: "regra de dominio", dados: strings.Replace(valido, `"faixa":"C"`, `"faixa":"Z"`, 1), wantErr: cliente.ErrDadosInvalidos},
		{name: "id duplicado", dados: "[" + valido[1:len(valido)-1] + "," + valido[1:]},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := memoria.New([]byte(tt.dados))
			if err == nil {
				t.Fatal("New() sem erro, want erro")
			}
			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Errorf("New() erro = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
