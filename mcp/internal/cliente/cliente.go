// Package cliente é o domínio: o cadastro completo do cliente PJ e suas regras.
//
// Não depende de nenhum outro pacote interno nem de detalhes de transporte ou
// armazenamento (não há tags JSON aqui). Quem lê do JSON, do banco ou responde via
// MCP converte de/para estes tipos.
package cliente

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Centavos representa dinheiro como inteiro de centavos.
// float64 não representa 0,10 exatamente e acumula erro em somas; int64 é exato.
type Centavos int64

// Porte da empresa.
type Porte string

// Portes aceitos.
const (
	PorteME  Porte = "ME"
	PorteEPP Porte = "EPP"
)

// Faixa do score interno, de A (melhor) a D (pior).
type Faixa string

// Faixas aceitas.
const (
	FaixaA Faixa = "A"
	FaixaB Faixa = "B"
	FaixaC Faixa = "C"
	FaixaD Faixa = "D"
)

// Impacto de um fator sobre o score.
type Impacto string

// Impactos aceitos.
const (
	ImpactoPositivo Impacto = "positivo"
	ImpactoNeutro   Impacto = "neutro"
	ImpactoNegativo Impacto = "negativo"
)

// Limites do valor do score interno.
const (
	ScoreMinimo = 0
	ScoreMaximo = 1000
)

// FatorScore explica parte do score: por que ele subiu ou desceu.
type FatorScore struct {
	Nome    string
	Impacto Impacto
	Detalhe string
}

// Score é o score interno calculado pela área de crédito e lido do cadastro.
// Nenhuma camada deste sistema calcula ou altera o score.
type Score struct {
	Valor   int
	Faixa   Faixa
	Fatores []FatorScore
}

// LimiteCredito contratado e quanto dele está em uso.
type LimiteCredito struct {
	Contratado Centavos
	Utilizado  Centavos
}

// CobrancasVencidas resume os títulos em atraso.
type CobrancasVencidas struct {
	Quantidade int
	Valor      Centavos
}

// MovimentoMensal são as entradas (créditos) de um mês.
// Mes é sempre o primeiro dia do mês, em UTC.
type MovimentoMensal struct {
	Mes      time.Time
	Entradas Centavos
}

// Cliente é o cadastro completo, que existe só dentro do servidor.
// Para o agente saem apenas visões seguras montadas pelos casos de uso.
type Cliente struct {
	ID                ID
	RazaoSocial       string
	CNPJ              CNPJ
	Segmento          string
	Porte             Porte
	ClienteDesde      time.Time
	Score             Score
	Produtos          []string
	LimiteCredito     LimiteCredito
	CobrancasVencidas CobrancasVencidas
	Movimentacao3M    []MovimentoMensal
}

// Validar confere as regras do domínio e devolve todas as violações de uma vez
// (errors.Join), para que um cadastro ruim seja corrigido numa passada só.
func (c Cliente) Validar() error {
	var erros []error
	falha := func(motivo string) {
		erros = append(erros, fmt.Errorf("%w: %s", ErrDadosInvalidos, motivo))
	}

	if _, err := ParseID(string(c.ID)); err != nil {
		falha("id deve ser uuid v4 em minúsculas")
	}
	if strings.TrimSpace(c.RazaoSocial) == "" {
		falha("razao_social vazia")
	}
	if c.CNPJ.Vazio() {
		falha("cnpj vazio")
	}
	if strings.TrimSpace(c.Segmento) == "" {
		falha("segmento vazio")
	}
	if c.Porte != PorteME && c.Porte != PorteEPP {
		falha(fmt.Sprintf("porte %q desconhecido", c.Porte))
	}
	if c.ClienteDesde.IsZero() {
		falha("cliente_desde vazio")
	}
	if c.Score.Valor < ScoreMinimo || c.Score.Valor > ScoreMaximo {
		falha(fmt.Sprintf("score %d fora de [%d, %d]", c.Score.Valor, ScoreMinimo, ScoreMaximo))
	}
	if !slices.Contains([]Faixa{FaixaA, FaixaB, FaixaC, FaixaD}, c.Score.Faixa) {
		falha(fmt.Sprintf("faixa %q desconhecida", c.Score.Faixa))
	}
	for _, f := range c.Score.Fatores {
		if !slices.Contains([]Impacto{ImpactoPositivo, ImpactoNeutro, ImpactoNegativo}, f.Impacto) {
			falha(fmt.Sprintf("fator %q com impacto %q desconhecido", f.Nome, f.Impacto))
		}
	}
	if c.LimiteCredito.Contratado < 0 || c.LimiteCredito.Utilizado < 0 {
		falha("limite de crédito negativo")
	}
	if c.CobrancasVencidas.Quantidade < 0 || c.CobrancasVencidas.Valor < 0 {
		falha("cobranças vencidas negativas")
	}
	// Quantidade e valor andam juntos: zero cobranças com valor (ou o contrário) é dado corrompido.
	if (c.CobrancasVencidas.Quantidade == 0) != (c.CobrancasVencidas.Valor == 0) {
		falha("cobranças vencidas com quantidade e valor inconsistentes")
	}
	for i, m := range c.Movimentacao3M {
		if m.Entradas < 0 {
			falha(fmt.Sprintf("entradas negativas em %s", m.Mes.Format("2006-01")))
		}
		// Ordem cronológica estrita: o agente calcula a variação assumindo essa ordem.
		if i > 0 && !m.Mes.After(c.Movimentacao3M[i-1].Mes) {
			falha(fmt.Sprintf("movimentação fora de ordem cronológica em %s", m.Mes.Format("2006-01")))
		}
	}

	return errors.Join(erros...)
}

// Clonar devolve uma cópia profunda. O repositório em memória entrega clones para
// que quem consome não consiga alterar, por acidente, o dado guardado (slices
// compartilham o array de baixo).
func (c Cliente) Clonar() Cliente {
	c.Produtos = slices.Clone(c.Produtos)
	c.Score.Fatores = slices.Clone(c.Score.Fatores)
	c.Movimentacao3M = slices.Clone(c.Movimentacao3M)
	return c
}
