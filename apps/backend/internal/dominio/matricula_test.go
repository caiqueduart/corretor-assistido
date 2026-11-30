package dominio

import "testing"

func TestNormalizarMatricula(t *testing.T) {
	validas := map[string]string{" 2026080012 ": "2026080012", "ab-2026/3": "AB-2026/3", "2026.08.12": "2026.08.12"}
	for entrada, esperada := range validas {
		if m, ok := NormalizarMatricula(entrada); !ok || m != esperada {
			t.Errorf("%q: %q %v", entrada, m, ok)
		}
	}
	for _, invalida := range []string{"", "123", "Ana Souza", "ANASOUZA", "2026 0812", "-2026", "123456789012345678901", "2026#1"} {
		if _, ok := NormalizarMatricula(invalida); ok {
			t.Errorf("%q aceita", invalida)
		}
	}
}
