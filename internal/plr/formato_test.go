package plr

import "testing"

func TestFormatos(t *testing.T) {
	casos := []struct{ got, quer string }{
		{Moeda(0), "R$ 0,00"},
		{Moeda(999.999), "R$ 1.000,00"},
		{Moeda(11620), "R$ 11.620,00"},
		{Moeda(1234567.891), "R$ 1.234.567,89"},
		{Moeda(-1500.5), "R$ -1.500,50"},
		{Numero(123, 0), "123"},
		{Numero(1000, 0), "1.000"},
		{Percentual(0), "0%"},
		{Percentual(7.5), "7,5%"},
		{Percentual(15), "15%"},
		{Percentual(3.29), "3,29%"},
		{Enxuto(2), "2"},
		{Enxuto(1.5), "1,5"},
		{Enxuto(12000.25), "12.000,25"},
	}
	for _, c := range casos {
		if c.got != c.quer {
			t.Errorf("got %q, quer %q", c.got, c.quer)
		}
	}
}

func TestInterpretarNumero(t *testing.T) {
	bons := map[string]float64{
		"7000":          7000,
		"7000.50":       7000.5,
		"7000,50":       7000.5,
		"7.000,50":      7000.5,
		"1.234.567,89":  1234567.89,
		"1.234.567":     1234567,
		"R$ 7.000,50":   7000.5,
		"r$7000":        7000,
		"83%":           83,
		"0,83":          0.83,
		"0.83":          0.83,
		"  2,2  ":       2.2,
		"1.5":           1.5,
		"7.000":         7000,
		"12.500":        12500,
		"-7.000":        -7000,
		"0.835":         0.835,
		"7.00":          7,
		"7000.123":      7000.123,
		"-10":           -10,
		"R$\u00a01.000": 1000,
	}
	for texto, quer := range bons {
		got, err := InterpretarNumero(texto)
		if err != nil || got != quer {
			t.Errorf("InterpretarNumero(%q) = %v, %v; quer %v", texto, got, err, quer)
		}
	}
	for _, ruim := range []string{"", "   ", "abc", "1,2,3", "R$", "12x"} {
		if _, err := InterpretarNumero(ruim); err == nil {
			t.Errorf("InterpretarNumero(%q) deveria falhar", ruim)
		}
	}
}
