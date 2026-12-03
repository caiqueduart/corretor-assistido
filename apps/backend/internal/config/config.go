// Package config lê a configuração do servidor a partir de variáveis de ambiente.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Endereco string // ADDR
	BancoArq string // DB_PATH

	// IA que faz a correção, no formato de chat da OpenAI (Gemini por padrão;
	// outro serviço compatível troca só a URL e o modelo).
	IAAPIKey  string // IA_API_KEY
	IAModelo  string // IA_MODELO
	IABaseURL string // IA_BASE_URL
	// IA_RACIOCINIO: nível de raciocínio do modelo (low, medium, high). Baixo deixa a correção
	// bem mais rápida; vazio ("-") deixa o padrão do serviço.
	IARaciocinio string

	CorrecaoConcorrencia int           // CORRECAO_CONCORRENCIA
	CorrecaoTimeout      time.Duration // CORRECAO_TIMEOUT

	SessaoDuracao time.Duration // SESSAO_DURACAO

	AdminEmail string // ADMIN_EMAIL
	AdminSenha string // ADMIN_SENHA
	AdminNome  string // ADMIN_NOME

	MaxUploadMB int // MAX_UPLOAD_MB
}

func Carregar() (Config, error) {
	c := Config{
		Endereco:             env("ADDR", ":8080"),
		BancoArq:             env("DB_PATH", "./dados/corretor.db"),
		IAAPIKey:             os.Getenv("IA_API_KEY"),
		IAModelo:             env("IA_MODELO", "gemini-3.5-flash"),
		IABaseURL:            strings.TrimRight(env("IA_BASE_URL", "https://generativelanguage.googleapis.com/v1beta/openai"), "/"),
		IARaciocinio:         env("IA_RACIOCINIO", "low"),
		AdminEmail:           os.Getenv("ADMIN_EMAIL"),
		AdminSenha:           os.Getenv("ADMIN_SENHA"),
		AdminNome:            env("ADMIN_NOME", "Administrador"),
		CorrecaoConcorrencia: 4,
		CorrecaoTimeout:      6 * time.Minute,
		SessaoDuracao:        12 * time.Hour,
		MaxUploadMB:          10,
	}
	var err error
	if c.CorrecaoConcorrencia, err = envInt("CORRECAO_CONCORRENCIA", c.CorrecaoConcorrencia, 1, 64); err != nil {
		return c, err
	}
	if c.MaxUploadMB, err = envInt("MAX_UPLOAD_MB", c.MaxUploadMB, 1, 100); err != nil {
		return c, err
	}
	if c.CorrecaoTimeout, err = envDur("CORRECAO_TIMEOUT", c.CorrecaoTimeout); err != nil {
		return c, err
	}
	if c.SessaoDuracao, err = envDur("SESSAO_DURACAO", c.SessaoDuracao); err != nil {
		return c, err
	}
	if c.IARaciocinio == "-" {
		c.IARaciocinio = ""
	}
	return c, nil
}

func env(k, padrao string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return padrao
}

func envInt(k string, padrao, min, max int) (int, error) {
	v := os.Getenv(k)
	if v == "" {
		return padrao, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < min || n > max {
		return 0, fmt.Errorf("%s: use um número entre %d e %d", k, min, max)
	}
	return n, nil
}

func envDur(k string, padrao time.Duration) (time.Duration, error) {
	v := os.Getenv(k)
	if v == "" {
		return padrao, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("%s: use uma duração como 90s ou 12h", k)
	}
	return d, nil
}
