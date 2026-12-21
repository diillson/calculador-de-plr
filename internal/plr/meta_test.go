package plr

import (
	"errors"
	"strings"
	"testing"
)

func TestMetasSomamAParticipacao(t *testing.T) {
	total, err := Calcular(Entrada{Salario: 7000, Multiplicador: 2, Participacao: 83, Meses: 12})
	if err != nil {
		t.Fatal(err)
	}
	metas, err := Calcular(Entrada{Salario: 7000, Multiplicador: 2, Meses: 12, Metas: []Meta{
		{Nome: "lucro", Pontos: 40}, {Nome: "vendas", Pontos: 25}, {Nome: "qualidade", Peso: 20, Atingimento: 90},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if metas.ParticipacaoPct != 83 {
		t.Fatalf("participação = %v, esperado 83", metas.ParticipacaoPct)
	}
	if metas.Bruto != total.Bruto || metas.Liquido != total.Liquido {
		t.Errorf("metas (%v/%v) deveriam dar o mesmo que o total (%v/%v)", metas.Bruto, metas.Liquido, total.Bruto, total.Liquido)
	}
	if len(metas.Metas) != 3 || metas.Metas[2].Pontos != 18 {
		t.Errorf("pontos por meta errados: %+v", metas.Metas)
	}
}

func TestMetasPontosAbaixoDeUmNaoViramFracao(t *testing.T) {
	// Na participação total, 0,5 quer dizer 50%. Em uma meta, 0,5 é meio ponto.
	r, err := Calcular(Entrada{Salario: 10000, Multiplicador: 1, Meses: 12, Metas: []Meta{{Pontos: 0.5}}})
	if err != nil {
		t.Fatal(err)
	}
	if r.ParticipacaoPct != 0.5 || r.Bruto != 50 {
		t.Errorf("participação %v e bruto %v, esperado 0,5 e 50", r.ParticipacaoPct, r.Bruto)
	}
}

func TestMetasInvalidas(t *testing.T) {
	base := Entrada{Salario: 7000, Multiplicador: 2, Meses: 12}
	casos := []struct {
		nome   string
		muda   func(*Entrada)
		espera error
	}{
		{"com participação total", func(e *Entrada) { e.Participacao = 80; e.Metas = []Meta{{Pontos: 10}} }, ErrMetasETotal},
		{"com bruto informado", func(e *Entrada) { e.Bruto = 5000; e.Metas = []Meta{{Pontos: 10}} }, ErrMetasBruto},
		{"todas zeradas", func(e *Entrada) { e.Metas = []Meta{{Pontos: 0}, {Peso: 30, Atingimento: 0}} }, ErrParticipacao},
		{"negativa", func(e *Entrada) { e.Metas = []Meta{{Pontos: -5}} }, ErrNegativo},
		{"pontos e peso juntos", func(e *Entrada) { e.Metas = []Meta{{Pontos: 5, Peso: 10, Atingimento: 50}} }, ErrMetaDupla},
	}
	for _, c := range casos {
		e := base
		c.muda(&e)
		if _, err := Calcular(e); !errors.Is(err, c.espera) {
			t.Errorf("%s: erro %v, esperado %v", c.nome, err, c.espera)
		}
	}
}

func TestInterpretarMeta(t *testing.T) {
	casos := []struct {
		texto  string
		espera Meta
	}{
		{"lucro:40", Meta{Nome: "lucro", Pontos: 40}},
		{" Vendas do ano : 25,5% ", Meta{Nome: "Vendas do ano", Pontos: 25.5}},
		{"30", Meta{Pontos: 30}},
		{"qualidade:20x90", Meta{Nome: "qualidade", Peso: 20, Atingimento: 90}},
		{"50% X 110%", Meta{Peso: 50, Atingimento: 110}},
		{"nps:30×0", Meta{Nome: "nps", Peso: 30}},
	}
	for _, c := range casos {
		m, err := InterpretarMeta(c.texto)
		if err != nil || m != c.espera {
			t.Errorf("InterpretarMeta(%q) = %+v, %v; esperado %+v", c.texto, m, err, c.espera)
		}
	}
	for _, ruim := range []string{"lucro:", "lucro:abc", "x90", "0x90", "lucro:-5", ""} {
		if _, err := InterpretarMeta(ruim); err == nil {
			t.Errorf("InterpretarMeta(%q) deveria falhar", ruim)
		}
	}
	lista, err := InterpretarMetas("lucro:40; vendas:25 ;; 20x90")
	if err != nil || len(lista) != 3 {
		t.Errorf("InterpretarMetas = %+v, %v", lista, err)
	}
	if _, err := InterpretarMetas(" ; "); err == nil {
		t.Error("lista vazia deveria falhar")
	}
}

func TestFormulaAcompanhaAsOpcoes(t *testing.T) {
	base := Entrada{Salario: 7000, Multiplicador: 2, Participacao: 83, Meses: 12}
	casos := []struct {
		nome   string
		muda   func(*Entrada)
		espera string
	}{
		{"simples", func(*Entrada) {}, "PLR = salário × multiplicador × participação × meses ÷ 12"},
		{"metas em pontos", func(e *Entrada) { e.Participacao = 0; e.Metas = []Meta{{Pontos: 80}} }, "PLR = salário × multiplicador × soma das metas × meses ÷ 12"},
		{"metas com peso", func(e *Entrada) { e.Participacao = 0; e.Metas = []Meta{{Peso: 100, Atingimento: 80}} }, "soma das metas (peso × atingimento)"},
		{"aumento proporcional", func(e *Entrada) { e.Aumentos = []Aumento{{Mes: 7, Salario: 8500}} }, "PLR = soma de cada mês (salário do mês ÷ 12) × multiplicador × participação"},
		{"aumento com salário final", func(e *Entrada) { e.Aumentos = []Aumento{{Mes: 7, Salario: 8500}}; e.Criterio = "final" }, "PLR = salário final × multiplicador"},
		{"mês de referência", func(e *Entrada) { e.Aumentos = []Aumento{{Mes: 7, Salario: 8500}}; e.Criterio = "9" }, "PLR = salário de setembro × multiplicador"},
		{"parcela fixa", func(e *Entrada) { e.Fixo = 1000 }, "+ parcela fixa × meses ÷ 12"},
		{"bruto informado", func(e *Entrada) { *e = Entrada{Bruto: 9000} }, "PLR bruta informada"},
	}
	for _, c := range casos {
		e := base
		c.muda(&e)
		r, err := Calcular(e)
		if err != nil {
			t.Errorf("%s: %v", c.nome, err)
			continue
		}
		if !strings.Contains(r.Formula, c.espera) {
			t.Errorf("%s: fórmula %q não contém %q", c.nome, r.Formula, c.espera)
		}
	}
}
