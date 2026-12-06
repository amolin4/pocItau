package config_test

import (
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/alemolin4/pocitau/mcp/internal/config"
)

// ambiente cria um getenv falso a partir de um mapa, sem tocar no ambiente real.
func ambiente(vars map[string]string) func(string) string {
	return func(chave string) string { return vars[chave] }
}

func TestCarregar(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		vars    map[string]string
		want    config.Config
		wantErr error
	}{
		{
			name: "sem variaveis usa os padroes",
			vars: nil,
			want: config.Config{TimeoutConsulta: 2 * time.Second, NivelLog: slog.LevelInfo},
		},
		{
			name: "valores validos sao aplicados",
			vars: map[string]string{
				config.EnvTimeoutConsulta: "500ms",
				config.EnvNivelLog:        "debug",
			},
			want: config.Config{TimeoutConsulta: 500 * time.Millisecond, NivelLog: slog.LevelDebug},
		},
		{
			name:    "timeout em formato invalido",
			vars:    map[string]string{config.EnvTimeoutConsulta: "dois segundos"},
			wantErr: config.ErrConfigInvalida,
		},
		{
			name:    "timeout zero e rejeitado",
			vars:    map[string]string{config.EnvTimeoutConsulta: "0s"},
			wantErr: config.ErrConfigInvalida,
		},
		{
			name:    "nivel de log desconhecido",
			vars:    map[string]string{config.EnvNivelLog: "verboso"},
			wantErr: config.ErrConfigInvalida,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := config.Carregar(ambiente(tt.vars))
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Carregar() erro = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Carregar() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
