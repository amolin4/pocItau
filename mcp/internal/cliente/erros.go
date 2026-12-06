package cliente

import "errors"

// Erros de domínio. São sentinelas para que as camadas de fora (caso de uso,
// transporte) decidam a resposta com errors.Is, sem comparar texto.
var (
	// ErrIDInvalido: o ID não é um UUID v4 em minúsculas.
	ErrIDInvalido = errors.New("cliente: id inválido")
	// ErrCNPJInvalido: formato ou dígito verificador do CNPJ incorretos.
	ErrCNPJInvalido = errors.New("cliente: cnpj inválido")
	// ErrNaoEncontrado: não existe cliente com o ID informado.
	ErrNaoEncontrado = errors.New("cliente: não encontrado")
	// ErrDadosInvalidos: o cadastro viola alguma regra do domínio.
	ErrDadosInvalidos = errors.New("cliente: dados inválidos")
)
