// Package ia é o adaptador entre o corretor e o serviço de IA.
//
// O corretor só conhece a interface Provedor: monta as instruções, o texto e o
// formato esperado da resposta (JSON Schema) e recebe o JSON preenchido. Para
// usar outra IA, basta uma nova implementação de Provedor; nada mais muda.
// Hoje há uma implementação, ChatCompativel, que atende qualquer serviço no
// formato padrão de chat (/chat/completions): Gemini, por padrão.
package ia

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
	"time"
)

// Pedido é o que o corretor manda para a IA. Só instruções, texto e esquema:
// matrícula e perfil do estudante nunca entram aqui.
type Pedido struct {
	Nome    string         // nome curto do formato pedido (ex.: "correcao")
	Sistema string         // instruções
	Usuario string         // mensagem com o texto do estudante
	Esquema map[string]any // JSON Schema da resposta
}

// Provedor é um serviço de IA capaz de responder com JSON.
type Provedor interface {
	// Modelo identifica a IA usada (vai para os logs e a auditoria).
	Modelo() string
	// GerarJSON envia o pedido e decodifica a resposta em destino.
	// Os erros devolvidos embrulham um dos Err* abaixo.
	GerarJSON(ctx context.Context, p Pedido, destino any) error
}

// Erros que um provedor pode devolver. A API traduz cada um para o professor.
var (
	ErrRecusa         = errors.New("a IA recusou este texto")
	ErrFormato        = errors.New("a IA respondeu fora do formato esperado")
	ErrLimite         = errors.New("limite de uso da IA atingido")
	ErrCotaDiaria     = errors.New("cota diária da IA esgotada")
	ErrIndisponivel   = errors.New("a IA está indisponível no momento")
	ErrConfiguracao   = errors.New("a chave ou o modelo da IA estão incorretos")
	ErrTextoMuitoLong = errors.New("o texto é longo demais para uma correção")
)

// repetir chama enviar e decodifica o JSON da resposta em destino, repetindo
// nos erros temporários (espera >= 0) com recuo exponencial.
// espera < 0 indica erro definitivo; espera == 0 usa o intervalo padrão.
func repetir(ctx context.Context, tentativas int, enviar func() (string, time.Duration, error), destino any) error {
	if tentativas <= 0 {
		tentativas = 5
	}
	var ultimo error
	for t := 0; t < tentativas; t++ {
		texto, espera, err := enviar()
		if err == nil {
			if err := json.Unmarshal([]byte(texto), destino); err != nil {
				return fmt.Errorf("%w: %v", ErrFormato, err)
			}
			return nil
		}
		ultimo = err
		if espera < 0 || t == tentativas-1 {
			break
		}
		if espera == 0 {
			// 2 s, 4 s, 8 s, 16 s: o Gemini grátis devolve 503 em picos e se recupera em segundos.
			espera = time.Duration(2<<t)*time.Second + time.Duration(rand.IntN(1000))*time.Millisecond
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(espera):
		}
	}
	return ultimo
}

// retryAfter lê o cabeçalho Retry-After (em segundos), limitado a 20 s.
func retryAfter(v string) time.Duration {
	if s, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && s >= 0 {
		d := time.Duration(s) * time.Second
		if d == 0 {
			d = time.Millisecond // 0 significa "tente já"; 0 aqui é reservado para o intervalo padrão
		}
		if d > 20*time.Second {
			d = 20 * time.Second
		}
		return d
	}
	return 0
}
