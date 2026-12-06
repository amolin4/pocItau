// Package consulta reúne os casos de uso de leitura do cliente.
//
// Cada caso de uso devolve uma VISÃO segura do cadastro: só os campos que aquela
// ferramenta precisa expor, com os sensíveis já mascarados. O cadastro completo
// (cliente.Cliente) nunca sai deste pacote.
//
// Aqui não se calcula nada (tempo de conta, % do limite, variação): isso é papel
// do agente. O servidor só entrega os dados de forma confiável.
package consulta

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/alemolin4/pocitau/mcp/internal/cliente"
)

// Repositorio é a porta de dados que os casos de uso precisam.
// Fica definida aqui, do lado de quem consome: memória, banco ou um falso nos
// testes são intercambiáveis sem mudar este pacote.
type Repositorio interface {
	BuscarPorID(ctx context.Context, id cliente.ID) (cliente.Cliente, error)
}

// Servico executa as consultas.
type Servico struct {
	repo Repositorio
}

// New cria o serviço de consultas.
func New(repo Repositorio) *Servico {
	return &Servico{repo: repo}
}

// Perfil é a visão cadastral exposta ao agente (ClientProfile).
type Perfil struct {
	ID            cliente.ID
	RazaoSocial   string
	CNPJMascarado string
	Segmento      string
	Porte         cliente.Porte
	ClienteDesde  time.Time
	Produtos      []string
}

// Score é a visão do score interno, com os fatores que o explicam.
type Score struct {
	ClienteID cliente.ID
	Valor     int
	Faixa     cliente.Faixa
	Fatores   []cliente.FatorScore
}

// ResumoRelacionamento é a visão financeira usada pelo agente para os cálculos e alertas.
type ResumoRelacionamento struct {
	ClienteID         cliente.ID
	LimiteCredito     cliente.LimiteCredito
	CobrancasVencidas cliente.CobrancasVencidas
	Movimentacao3M    []cliente.MovimentoMensal
}

// Perfil devolve os dados cadastrais do cliente, com o CNPJ mascarado.
func (s *Servico) Perfil(ctx context.Context, idBruto string) (Perfil, error) {
	c, err := s.buscar(ctx, idBruto)
	if err != nil {
		return Perfil{}, fmt.Errorf("consultando perfil: %w", err)
	}
	return Perfil{
		ID:            c.ID,
		RazaoSocial:   c.RazaoSocial,
		CNPJMascarado: c.CNPJ.Mascarado(),
		Segmento:      c.Segmento,
		Porte:         c.Porte,
		ClienteDesde:  c.ClienteDesde,
		Produtos:      slices.Clone(c.Produtos),
	}, nil
}

// Score devolve o score interno como está no cadastro: nunca recalculado.
func (s *Servico) Score(ctx context.Context, idBruto string) (Score, error) {
	c, err := s.buscar(ctx, idBruto)
	if err != nil {
		return Score{}, fmt.Errorf("consultando score: %w", err)
	}
	return Score{
		ClienteID: c.ID,
		Valor:     c.Score.Valor,
		Faixa:     c.Score.Faixa,
		Fatores:   slices.Clone(c.Score.Fatores),
	}, nil
}

// ResumoRelacionamento devolve limite de crédito, cobranças vencidas e movimentação.
func (s *Servico) ResumoRelacionamento(ctx context.Context, idBruto string) (ResumoRelacionamento, error) {
	c, err := s.buscar(ctx, idBruto)
	if err != nil {
		return ResumoRelacionamento{}, fmt.Errorf("consultando resumo de relacionamento: %w", err)
	}
	return ResumoRelacionamento{
		ClienteID:         c.ID,
		LimiteCredito:     c.LimiteCredito,
		CobrancasVencidas: c.CobrancasVencidas,
		Movimentacao3M:    slices.Clone(c.Movimentacao3M),
	}, nil
}

// buscar valida o ID antes de tocar na fonte de dados: entrada ruim nunca chega
// ao repositório, seja qual for o transporte que chamou.
func (s *Servico) buscar(ctx context.Context, idBruto string) (cliente.Cliente, error) {
	id, err := cliente.ParseID(idBruto)
	if err != nil {
		return cliente.Cliente{}, err
	}
	return s.repo.BuscarPorID(ctx, id)
}
