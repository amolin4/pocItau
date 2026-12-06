package cliente

import (
	"fmt"
	"log/slog"
	"strings"
)

// tamanhoCNPJ é o número de caracteres do CNPJ sem pontuação.
const tamanhoCNPJ = 14

// CNPJ guarda o número completo, mas TODAS as formas de imprimir ou serializar
// (String, GoString, MarshalText, LogValue) devolvem a versão mascarada.
// É defesa em profundidade: mesmo que alguém logue ou serialize o cliente por engano,
// o número completo não vaza.
//
// Aceita o formato alfanumérico (em vigor desde julho de 2026): os 12 primeiros
// caracteres podem ser letras maiúsculas ou dígitos; os 2 verificadores são sempre dígitos.
type CNPJ struct {
	valor string // 14 caracteres, sem pontuação
}

// ParseCNPJ aceita o CNPJ com ou sem pontuação e valida os dígitos verificadores.
func ParseCNPJ(s string) (CNPJ, error) {
	limpo := strings.ToUpper(strings.NewReplacer(".", "", "/", "", "-", "", " ", "").Replace(s))

	// O valor recebido não entra na mensagem de erro: seria vazar o CNPJ no log.
	if len(limpo) != tamanhoCNPJ {
		return CNPJ{}, fmt.Errorf("%w: tamanho deve ser %d", ErrCNPJInvalido, tamanhoCNPJ)
	}
	for i := range tamanhoCNPJ {
		c := limpo[i]
		ehDigito := c >= '0' && c <= '9'
		ehLetra := c >= 'A' && c <= 'Z'
		if i >= 12 && !ehDigito {
			return CNPJ{}, fmt.Errorf("%w: dígitos verificadores devem ser numéricos", ErrCNPJInvalido)
		}
		if !ehDigito && !ehLetra {
			return CNPJ{}, fmt.Errorf("%w: caractere inválido na posição %d", ErrCNPJInvalido, i+1)
		}
	}
	if strings.Count(limpo, limpo[:1]) == tamanhoCNPJ {
		// Ex.: 00000000000000 passa no cálculo do DV, mas não é um CNPJ válido.
		return CNPJ{}, fmt.Errorf("%w: caracteres todos iguais", ErrCNPJInvalido)
	}
	if limpo[12:] != digitosVerificadores(limpo[:12]) {
		return CNPJ{}, fmt.Errorf("%w: dígito verificador não confere", ErrCNPJInvalido)
	}
	return CNPJ{valor: limpo}, nil
}

// digitosVerificadores calcula os 2 DVs pelo módulo 11 da Receita Federal.
// O valor de cada caractere é o código ASCII menos 48, o que dá o mesmo resultado
// para dígitos e cobre as letras do CNPJ alfanumérico.
func digitosVerificadores(base string) string {
	calcular := func(s string) byte {
		soma := 0
		peso := 2
		for i := len(s) - 1; i >= 0; i-- {
			soma += int(s[i]-'0') * peso
			peso++
			if peso > 9 {
				peso = 2
			}
		}
		resto := soma % 11
		if resto < 2 {
			return '0'
		}
		return byte('0' + 11 - resto)
	}
	d1 := calcular(base)
	d2 := calcular(base + string(d1))
	return string([]byte{d1, d2})
}

// Mascarado devolve o CNPJ no formato exposto ao agente: **.***.678/0001-**.
// Fica visível só o trecho que ajuda o gerente a conferir (fim da raiz e a filial),
// sem permitir reconstruir o número.
func (c CNPJ) Mascarado() string {
	if c.valor == "" {
		return ""
	}
	return "**.***." + c.valor[5:8] + "/" + c.valor[8:12] + "-**"
}

// Vazio informa se o CNPJ não foi preenchido.
func (c CNPJ) Vazio() bool { return c.valor == "" }

// String implementa fmt.Stringer com a versão mascarada.
func (c CNPJ) String() string { return c.Mascarado() }

// GoString cobre o verbo %#v, que não usa String.
func (c CNPJ) GoString() string { return c.Mascarado() }

// MarshalText faz encoding/json e afins serializarem só a versão mascarada.
func (c CNPJ) MarshalText() ([]byte, error) { return []byte(c.Mascarado()), nil }

// LogValue faz o slog registrar só a versão mascarada.
func (c CNPJ) LogValue() slog.Value { return slog.StringValue(c.Mascarado()) }
