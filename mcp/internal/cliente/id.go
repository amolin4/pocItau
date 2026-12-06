package cliente

import (
	"fmt"
	"regexp"
)

// ID identifica um cliente. É um UUID v4 em minúsculas: não dá para adivinhar
// (ao contrário de IDs sequenciais) e o formato é validado antes de qualquer consulta.
type ID string

// uuidV4 aceita só minúsculas, versão 4 e variante RFC 4122 (8, 9, a ou b).
var uuidV4 = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

// ParseID valida s e devolve o ID. Não normaliza maiúsculas de propósito: a regra
// do projeto é UUID em minúsculas, e aceitar variações esconderia erro de integração.
func ParseID(s string) (ID, error) {
	if !uuidV4.MatchString(s) {
		return "", fmt.Errorf("%w: %q", ErrIDInvalido, s)
	}
	return ID(s), nil
}

// String devolve o ID como texto.
func (id ID) String() string { return string(id) }
