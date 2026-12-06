package consulta_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/alemolin4/pocitau/mcp/internal/cliente"
	"github.com/alemolin4/pocitau/mcp/internal/consulta"
)

const idTeste = "3f2b8c1e-7a4d-4e5f-9b6a-1c2d3e4f5a61"

// repoFalso implementa consulta.Repositorio sem depender da infra.
type repoFalso struct {
	clientes map[cliente.ID]cliente.Cliente
	err      error // se preenchido, toda busca falha com ele
	chamadas int
}

func (r *repoFalso) BuscarPorID(_ context.Context, id cliente.ID) (cliente.Cliente, error) {
	r.chamadas++
	if r.err != nil {
		return cliente.Cliente{}, r.err
	}
	c, ok := r.clientes[id]
	if !ok {
		return cliente.Cliente{}, cliente.ErrNaoEncontrado
	}
	return c, nil
}

func novoRepo(t *testing.T) *repoFalso {
	t.Helper()
	cnpj, err := cliente.ParseCNPJ("12345678000195")
	if err != nil {
		t.Fatalf("ParseCNPJ: %v", err)
	}
	c := cliente.Cliente{
		ID:           idTeste,
		RazaoSocial:  "Padaria Teste Ltda",
		CNPJ:         cnpj,
		Segmento:     "Alimentação",
		Porte:        cliente.PorteEPP,
		ClienteDesde: time.Date(2019, 3, 12, 0, 0, 0, 0, time.UTC),
		Score: cliente.Score{Valor: 820, Faixa: cliente.FaixaA, Fatores: []cliente.FatorScore{
			{Nome: "pontualidade", Impacto: cliente.ImpactoPositivo, Detalhe: "sem atrasos"},
		}},
		Produtos:          []string{"conta_pj", "boleto"},
		LimiteCredito:     cliente.LimiteCredito{Contratado: 5_000_000, Utilizado: 1_200_000},
		CobrancasVencidas: cliente.CobrancasVencidas{Quantidade: 1, Valor: 10_000},
		Movimentacao3M: []cliente.MovimentoMensal{
			{Mes: time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC), Entradas: 4_120_000},
		},
	}
	return &repoFalso{clientes: map[cliente.ID]cliente.Cliente{c.ID: c}}
}

func TestPerfil(t *testing.T) {
	t.Parallel()

	repo := novoRepo(t)
	got, err := consulta.New(repo).Perfil(t.Context(), idTeste)
	if err != nil {
		t.Fatalf("Perfil: %v", err)
	}
	if got.CNPJMascarado != "**.***.678/0001-**" {
		t.Errorf("CNPJMascarado = %q, want **.***.678/0001-**", got.CNPJMascarado)
	}
	if got.RazaoSocial != "Padaria Teste Ltda" || got.Porte != cliente.PorteEPP || len(got.Produtos) != 2 {
		t.Errorf("Perfil incompleto: %+v", got)
	}

	// A visão é independente do cadastro: alterá-la não mexe no repositório.
	got.Produtos[0] = "alterado"
	if repo.clientes[idTeste].Produtos[0] == "alterado" {
		t.Error("Perfil compartilha Produtos com o cadastro")
	}
}

func TestScore_DevolveOValorDoCadastro(t *testing.T) {
	t.Parallel()

	got, err := consulta.New(novoRepo(t)).Score(t.Context(), idTeste)
	if err != nil {
		t.Fatalf("Score: %v", err)
	}
	if got.Valor != 820 || got.Faixa != cliente.FaixaA || len(got.Fatores) != 1 {
		t.Errorf("Score = %+v, want 820/A com 1 fator", got)
	}
}

func TestResumoRelacionamento(t *testing.T) {
	t.Parallel()

	got, err := consulta.New(novoRepo(t)).ResumoRelacionamento(t.Context(), idTeste)
	if err != nil {
		t.Fatalf("ResumoRelacionamento: %v", err)
	}
	if got.LimiteCredito.Utilizado != 1_200_000 || got.CobrancasVencidas.Quantidade != 1 || len(got.Movimentacao3M) != 1 {
		t.Errorf("ResumoRelacionamento = %+v", got)
	}
}

func TestConsultas_Erros(t *testing.T) {
	t.Parallel()

	errBanco := errors.New("banco fora do ar")
	consultas := map[string]func(*consulta.Servico, context.Context, string) error{
		"perfil": func(s *consulta.Servico, ctx context.Context, id string) error {
			_, err := s.Perfil(ctx, id)
			return err
		},
		"score": func(s *consulta.Servico, ctx context.Context, id string) error {
			_, err := s.Score(ctx, id)
			return err
		},
		"resumo": func(s *consulta.Servico, ctx context.Context, id string) error {
			_, err := s.ResumoRelacionamento(ctx, id)
			return err
		},
	}

	tests := []struct {
		name         string
		id           string
		errRepo      error
		wantErr      error
		wantChamadas int
	}{
		{name: "id invalido nao chega ao repositorio", id: "CLI-001", wantErr: cliente.ErrIDInvalido, wantChamadas: 0},
		{name: "cliente inexistente", id: "00000000-0000-4000-8000-000000000000", wantErr: cliente.ErrNaoEncontrado, wantChamadas: 1},
		{name: "falha da fonte de dados", id: idTeste, errRepo: errBanco, wantErr: errBanco, wantChamadas: 1},
	}

	for _, tt := range tests {
		for nome, consultar := range consultas {
			t.Run(strings.Join([]string{nome, tt.name}, "/"), func(t *testing.T) {
				t.Parallel()

				repo := novoRepo(t)
				repo.err = tt.errRepo
				err := consultar(consulta.New(repo), t.Context(), tt.id)
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("erro = %v, want %v", err, tt.wantErr)
				}
				if repo.chamadas != tt.wantChamadas {
					t.Errorf("chamadas ao repositório = %d, want %d", repo.chamadas, tt.wantChamadas)
				}
			})
		}
	}
}
