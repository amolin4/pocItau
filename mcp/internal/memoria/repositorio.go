// Package memoria é a infraestrutura de dados atual: um repositório em memória
// carregado de um JSON embutido no binário.
//
// Quando os dados forem para um banco, nasce outro pacote com o mesmo método
// BuscarPorID e só o main.go muda. Os casos de uso não percebem a troca.
package memoria

import (
	"bytes"
	"context"
	_ "embed" // necessário para o //go:embed abaixo
	"encoding/json"
	"fmt"
	"time"

	"github.com/alemolin4/pocitau/mcp/internal/cliente"
)

// clientesPadrao são os 3 clientes fictícios. Ficam embutidos no binário
// (go:embed): o servidor não depende de caminho de arquivo em tempo de execução.
//
//go:embed clientes.json
var clientesPadrao []byte

// Repositorio guarda os clientes num mapa indexado por ID.
// É imutável após a criação, então leituras concorrentes são seguras sem mutex.
type Repositorio struct {
	clientes map[cliente.ID]cliente.Cliente
}

// NewPadrao cria o repositório com os clientes fictícios embutidos.
func NewPadrao() (*Repositorio, error) {
	return New(clientesPadrao)
}

// New cria o repositório a partir de um JSON (lista de clientes).
// Todo cadastro é validado pelo domínio na carga: dado ruim falha na subida do
// servidor, e não no meio de um atendimento.
func New(dados []byte) (*Repositorio, error) {
	dec := json.NewDecoder(bytes.NewReader(dados))
	// Campo desconhecido no JSON costuma ser erro de digitação; melhor falhar alto.
	dec.DisallowUnknownFields()

	var registros []registro
	if err := dec.Decode(&registros); err != nil {
		return nil, fmt.Errorf("memoria: decodificando clientes: %w", err)
	}

	clientes := make(map[cliente.ID]cliente.Cliente, len(registros))
	for i, r := range registros {
		c, err := r.paraDominio()
		if err != nil {
			return nil, fmt.Errorf("memoria: cliente %d (%s): %w", i, r.ID, err)
		}
		if _, existe := clientes[c.ID]; existe {
			return nil, fmt.Errorf("memoria: cliente %d: id %s duplicado", i, c.ID)
		}
		clientes[c.ID] = c
	}
	return &Repositorio{clientes: clientes}, nil
}

// BuscarPorID devolve uma cópia do cliente ou cliente.ErrNaoEncontrado.
// Respeita o ctx como um banco faria: requisição já cancelada não é atendida.
func (r *Repositorio) BuscarPorID(ctx context.Context, id cliente.ID) (cliente.Cliente, error) {
	if err := ctx.Err(); err != nil {
		return cliente.Cliente{}, fmt.Errorf("memoria: buscando cliente: %w", err)
	}
	c, ok := r.clientes[id]
	if !ok {
		return cliente.Cliente{}, fmt.Errorf("memoria: buscando cliente %s: %w", id, cliente.ErrNaoEncontrado)
	}
	return c.Clonar(), nil
}

// registro é o formato do JSON. Fica separado do domínio para que mudar o formato
// de armazenamento não mexa nas entidades.
type registro struct {
	ID           string   `json:"id"`
	RazaoSocial  string   `json:"razao_social"`
	CNPJ         string   `json:"cnpj"`
	Segmento     string   `json:"segmento"`
	Porte        string   `json:"porte"`
	ClienteDesde string   `json:"cliente_desde"`
	Produtos     []string `json:"produtos"`
	ScoreInterno struct {
		Valor   int    `json:"valor"`
		Faixa   string `json:"faixa"`
		Fatores []struct {
			Nome    string `json:"nome"`
			Impacto string `json:"impacto"`
			Detalhe string `json:"detalhe"`
		} `json:"fatores"`
	} `json:"score_interno"`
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

// paraDominio converte o registro e aplica as validações do domínio.
func (r registro) paraDominio() (cliente.Cliente, error) {
	id, err := cliente.ParseID(r.ID)
	if err != nil {
		return cliente.Cliente{}, err
	}
	cnpj, err := cliente.ParseCNPJ(r.CNPJ)
	if err != nil {
		return cliente.Cliente{}, err
	}
	desde, err := time.Parse(time.DateOnly, r.ClienteDesde)
	if err != nil {
		return cliente.Cliente{}, fmt.Errorf("cliente_desde %q: %w", r.ClienteDesde, err)
	}

	fatores := make([]cliente.FatorScore, 0, len(r.ScoreInterno.Fatores))
	for _, f := range r.ScoreInterno.Fatores {
		fatores = append(fatores, cliente.FatorScore{
			Nome:    f.Nome,
			Impacto: cliente.Impacto(f.Impacto),
			Detalhe: f.Detalhe,
		})
	}

	movimentacao := make([]cliente.MovimentoMensal, 0, len(r.Movimentacao3M))
	for _, m := range r.Movimentacao3M {
		mes, err := time.Parse("2006-01", m.Mes)
		if err != nil {
			return cliente.Cliente{}, fmt.Errorf("mes %q: %w", m.Mes, err)
		}
		movimentacao = append(movimentacao, cliente.MovimentoMensal{
			Mes:      mes,
			Entradas: cliente.Centavos(m.EntradasCentavos),
		})
	}

	c := cliente.Cliente{
		ID:           id,
		RazaoSocial:  r.RazaoSocial,
		CNPJ:         cnpj,
		Segmento:     r.Segmento,
		Porte:        cliente.Porte(r.Porte),
		ClienteDesde: desde,
		Score: cliente.Score{
			Valor:   r.ScoreInterno.Valor,
			Faixa:   cliente.Faixa(r.ScoreInterno.Faixa),
			Fatores: fatores,
		},
		Produtos: r.Produtos,
		LimiteCredito: cliente.LimiteCredito{
			Contratado: cliente.Centavos(r.LimiteCredito.ContratadoCentavos),
			Utilizado:  cliente.Centavos(r.LimiteCredito.UtilizadoCentavos),
		},
		CobrancasVencidas: cliente.CobrancasVencidas{
			Quantidade: r.CobrancasVencidas.Quantidade,
			Valor:      cliente.Centavos(r.CobrancasVencidas.ValorCentavos),
		},
		Movimentacao3M: movimentacao,
	}
	if err := c.Validar(); err != nil {
		return cliente.Cliente{}, err
	}
	return c, nil
}
