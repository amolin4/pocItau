package cliente_test

import (
	"errors"
	"testing"

	"github.com/alemolin4/pocitau/mcp/internal/cliente"
)

func TestParseID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		entrada string
		wantErr error
	}{
		{name: "uuid v4 valido", entrada: "3f2b8c1e-7a4d-4e5f-9b6a-1c2d3e4f5a61"},
		{name: "variante b valida", entrada: "8d1e4a7c-2b3f-4c6d-b5e9-0f7b1d2c3e84"},
		{name: "vazio", entrada: "", wantErr: cliente.ErrIDInvalido},
		{name: "maiusculas sao rejeitadas", entrada: "3F2B8C1E-7A4D-4E5F-9B6A-1C2D3E4F5A61", wantErr: cliente.ErrIDInvalido},
		{name: "versao 1 e rejeitada", entrada: "3f2b8c1e-7a4d-1e5f-9b6a-1c2d3e4f5a61", wantErr: cliente.ErrIDInvalido},
		{name: "variante invalida", entrada: "3f2b8c1e-7a4d-4e5f-cb6a-1c2d3e4f5a61", wantErr: cliente.ErrIDInvalido},
		{name: "sem hifens", entrada: "3f2b8c1e7a4d4e5f9b6a1c2d3e4f5a61", wantErr: cliente.ErrIDInvalido},
		{name: "espaco extra", entrada: " 3f2b8c1e-7a4d-4e5f-9b6a-1c2d3e4f5a61", wantErr: cliente.ErrIDInvalido},
		{name: "id sequencial", entrada: "CLI-001", wantErr: cliente.ErrIDInvalido},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := cliente.ParseID(tt.entrada)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ParseID(%q) erro = %v, want %v", tt.entrada, err, tt.wantErr)
			}
			if err == nil && got.String() != tt.entrada {
				t.Errorf("ParseID(%q) = %q, want o mesmo valor", tt.entrada, got)
			}
		})
	}
}
