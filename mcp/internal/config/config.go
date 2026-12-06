// Package config carrega a configuração do servidor a partir de variáveis de ambiente.
//
// Seguimos o 12-factor: nenhum valor operacional (timeout, nível de log) fica fixo
// no código, e o mesmo binário roda em qualquer ambiente só trocando o ambiente.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
)

// Nomes das variáveis de ambiente aceitas.
const (
	EnvTimeoutConsulta = "FICHA_MCP_TIMEOUT_CONSULTA"
	EnvNivelLog        = "FICHA_MCP_NIVEL_LOG"
)

// Valores padrão, usados quando a variável não está definida.
const (
	timeoutConsultaPadrao = 2 * time.Second
	nivelLogPadrao        = slog.LevelInfo
)

// ErrConfigInvalida indica que alguma variável de ambiente tem valor inválido.
var ErrConfigInvalida = errors.New("config: valor inválido")

// Config reúne os parâmetros operacionais do servidor.
type Config struct {
	// TimeoutConsulta limita cada chamada de tool; protege o agente de esperar
	// indefinidamente quando a fonte de dados (hoje memória, amanhã banco) travar.
	TimeoutConsulta time.Duration
	// NivelLog controla o detalhe dos logs emitidos no stderr.
	NivelLog slog.Level
}

// Carregar lê a configuração usando getenv (normalmente os.Getenv).
// Receber a função em vez de ler o ambiente direto deixa os testes paralelos e isolados.
func Carregar(getenv func(string) string) (Config, error) {
	cfg := Config{
		TimeoutConsulta: timeoutConsultaPadrao,
		NivelLog:        nivelLogPadrao,
	}

	if v := strings.TrimSpace(getenv(EnvTimeoutConsulta)); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return Config{}, fmt.Errorf("%w: %s=%q: %w", ErrConfigInvalida, EnvTimeoutConsulta, v, err)
		}
		if d <= 0 {
			return Config{}, fmt.Errorf("%w: %s=%q deve ser positivo", ErrConfigInvalida, EnvTimeoutConsulta, v)
		}
		cfg.TimeoutConsulta = d
	}

	if v := strings.TrimSpace(getenv(EnvNivelLog)); v != "" {
		if err := cfg.NivelLog.UnmarshalText([]byte(v)); err != nil {
			return Config{}, fmt.Errorf("%w: %s=%q: %w", ErrConfigInvalida, EnvNivelLog, v, err)
		}
	}

	return cfg, nil
}
