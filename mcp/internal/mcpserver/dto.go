package mcpserver

import (
	"github.com/alemolin4/pocitau/mcp/internal/consulta"
)

// DTOs (Data Transfer Objects) de entrada e saída das tools.
//
// São o contrato com o agente: as tags json definem os nomes dos campos e as tags
// jsonschema viram a descrição de cada campo no schema publicado pela tool, que é
// o que o LLM lê. Ficam separados do domínio para que o contrato só mude de propósito.
//
// Datas saem como texto (AAAA-MM-DD e AAAA-MM) e dinheiro como inteiro de centavos,
// com o sufixo _centavos no nome para que o consumidor não confunda com reais.

// entradaCliente é a entrada comum das três tools.
type entradaCliente struct {
	ClientID string `json:"client_id" jsonschema:"ID do cliente (UUID v4 em minúsculas) vindo da sessão do gerente. Nunca invente nem deduza este valor."`
}

type perfilSaida struct {
	ID            string   `json:"id" jsonschema:"ID do cliente (UUID v4)"`
	RazaoSocial   string   `json:"razao_social" jsonschema:"nome da empresa"`
	CNPJMascarado string   `json:"cnpj_mascarado" jsonschema:"CNPJ mascarado no formato **.***.678/0001-**; o número completo nunca é exposto"`
	Segmento      string   `json:"segmento" jsonschema:"segmento de atuação, ex.: Alimentação, Tecnologia, Varejo"`
	Porte         string   `json:"porte" jsonschema:"porte da empresa: ME ou EPP"`
	ClienteDesde  string   `json:"cliente_desde" jsonschema:"início do relacionamento com o banco, formato AAAA-MM-DD"`
	Produtos      []string `json:"produtos" jsonschema:"produtos contratados, ex.: conta_pj, pix_cobranca, boleto, capital_de_giro"`
}

type fatorSaida struct {
	Nome    string `json:"nome" jsonschema:"identificador do fator"`
	Impacto string `json:"impacto" jsonschema:"efeito do fator sobre o score: positivo, neutro ou negativo"`
	Detalhe string `json:"detalhe" jsonschema:"explicação do fator em linguagem natural"`
}

type scoreSaida struct {
	ClientID string       `json:"client_id" jsonschema:"ID do cliente (UUID v4)"`
	Valor    int          `json:"valor" jsonschema:"score interno de 0 a 1000, como está no cadastro; não deve ser recalculado"`
	Faixa    string       `json:"faixa" jsonschema:"faixa do score, de A (melhor) a D (pior)"`
	Fatores  []fatorSaida `json:"fatores" jsonschema:"fatores que explicam o score"`
}

type limiteSaida struct {
	ContratadoCentavos int64 `json:"contratado_centavos" jsonschema:"limite contratado, em centavos de real"`
	UtilizadoCentavos  int64 `json:"utilizado_centavos" jsonschema:"parte do limite em uso, em centavos de real"`
}

type cobrancasSaida struct {
	Quantidade    int   `json:"quantidade" jsonschema:"número de cobranças vencidas em aberto"`
	ValorCentavos int64 `json:"valor_centavos" jsonschema:"soma das cobranças vencidas, em centavos de real"`
}

type movimentoSaida struct {
	Mes              string `json:"mes" jsonschema:"mês de referência, formato AAAA-MM"`
	EntradasCentavos int64  `json:"entradas_centavos" jsonschema:"total de entradas no mês, em centavos de real"`
}

type resumoSaida struct {
	ClientID          string           `json:"client_id" jsonschema:"ID do cliente (UUID v4)"`
	LimiteCredito     limiteSaida      `json:"limite_credito" jsonschema:"limite de crédito contratado e utilizado"`
	CobrancasVencidas cobrancasSaida   `json:"cobrancas_vencidas" jsonschema:"cobranças vencidas em aberto"`
	Movimentacao3M    []movimentoSaida `json:"movimentacao_3m" jsonschema:"entradas dos últimos três meses, do mais antigo para o mais recente"`
}

func novoPerfilSaida(p consulta.Perfil) perfilSaida {
	return perfilSaida{
		ID:            p.ID.String(),
		RazaoSocial:   p.RazaoSocial,
		CNPJMascarado: p.CNPJMascarado,
		Segmento:      p.Segmento,
		Porte:         string(p.Porte),
		ClienteDesde:  p.ClienteDesde.Format("2006-01-02"),
		// append em slice vazio garante [] (e não null) no JSON quando não há produtos.
		Produtos: append([]string{}, p.Produtos...),
	}
}

func novoScoreSaida(s consulta.Score) scoreSaida {
	fatores := make([]fatorSaida, 0, len(s.Fatores))
	for _, f := range s.Fatores {
		fatores = append(fatores, fatorSaida{Nome: f.Nome, Impacto: string(f.Impacto), Detalhe: f.Detalhe})
	}
	return scoreSaida{
		ClientID: s.ClienteID.String(),
		Valor:    s.Valor,
		Faixa:    string(s.Faixa),
		Fatores:  fatores,
	}
}

func novoResumoSaida(r consulta.ResumoRelacionamento) resumoSaida {
	movimentacao := make([]movimentoSaida, 0, len(r.Movimentacao3M))
	for _, m := range r.Movimentacao3M {
		movimentacao = append(movimentacao, movimentoSaida{
			Mes:              m.Mes.Format("2006-01"),
			EntradasCentavos: int64(m.Entradas),
		})
	}
	return resumoSaida{
		ClientID: r.ClienteID.String(),
		LimiteCredito: limiteSaida{
			ContratadoCentavos: int64(r.LimiteCredito.Contratado),
			UtilizadoCentavos:  int64(r.LimiteCredito.Utilizado),
		},
		CobrancasVencidas: cobrancasSaida{
			Quantidade:    r.CobrancasVencidas.Quantidade,
			ValorCentavos: int64(r.CobrancasVencidas.Valor),
		},
		Movimentacao3M: movimentacao,
	}
}
