package plr

import (
	"errors"
	"testing"
)

func base() Entrada {
	return Entrada{Salario: 7000, Multiplicador: 2, Participacao: 83, Meses: 12}
}

func TestSemAumentoOsCriteriosSaoIguais(t *testing.T) {
	for _, c := range []string{"", "proporcional", "final", "3", "set"} {
		e := base()
		e.Criterio = c
		r, err := Calcular(e)
		if err != nil {
			t.Fatalf("%q: %v", c, err)
		}
		if r.Bruto != 11620 || len(r.Alternativas) != 0 || len(r.Trechos) != 1 {
			t.Errorf("critério %q sem aumento: bruto %.2f, %d trechos, %d alternativas", c, r.Bruto, len(r.Trechos), len(r.Alternativas))
		}
	}
}

func TestAumentoProporcional(t *testing.T) {
	e := base()
	e.Aumentos = []Aumento{{Mes: 7, Salario: 8500}}
	r, err := Calcular(e)
	if err != nil {
		t.Fatal(err)
	}
	// jan–jun: 7.000 × 1,66 × 6/12 = 5.810; jul–dez: 8.500 × 1,66 × 6/12 = 7.055
	if r.Criterio != CriterioProporcional || !quase(r.Bruto, 12865) {
		t.Fatalf("critério %s, bruto %.2f", r.Criterio, r.Bruto)
	}
	quer := []Trecho{{1, 6, 6, 7000, 5810}, {7, 12, 6, 8500, 7055}}
	if len(r.Trechos) != 2 || r.Trechos[0] != quer[0] || r.Trechos[1] != quer[1] {
		t.Errorf("trechos %+v", r.Trechos)
	}
	// 12.865 × 15% − 1.360,25 = 569,50
	if !quase(r.Imposto, 569.50) || !quase(r.Liquido, 12295.50) {
		t.Errorf("imposto %.2f, líquido %.2f", r.Imposto, r.Liquido)
	}
	if len(r.Alternativas) != 2 || !r.Alternativas[0].Escolhida || r.Alternativas[1].Escolhida ||
		!quase(r.Alternativas[1].Bruto, 14110) || !quase(r.Alternativas[1].Liquido, 13283.03) {
		t.Errorf("alternativas %+v", r.Alternativas)
	}
}

func TestAumentoCriterioFinalEReferencia(t *testing.T) {
	e := base()
	e.Aumentos = []Aumento{{Mes: 7, Salario: 8500}}

	e.Criterio = "final"
	r, _ := Calcular(e)
	if !quase(r.Bruto, 14110) || r.SalarioReferencia != 8500 {
		t.Errorf("final: bruto %.2f, referência %.2f", r.Bruto, r.SalarioReferencia)
	}

	// Mês de referência antes do aumento: vale o salário antigo.
	e.Criterio = "jun"
	r, _ = Calcular(e)
	if r.Criterio != "6" || !quase(r.Bruto, 11620) || r.SalarioReferencia != 7000 {
		t.Errorf("referência junho: %s, bruto %.2f", r.Criterio, r.Bruto)
	}
	if len(r.Alternativas) != 3 || !r.Alternativas[2].Escolhida {
		t.Errorf("mês de referência deve entrar na comparação: %+v", r.Alternativas)
	}

	e.Criterio = "julho"
	r, _ = Calcular(e)
	if !quase(r.Bruto, 14110) {
		t.Errorf("referência julho: bruto %.2f", r.Bruto)
	}

	e.Criterio = "qualquer"
	if _, err := Calcular(e); err == nil {
		t.Error("critério desconhecido deveria falhar")
	}
}

func TestAumentoPercentualEEncadeado(t *testing.T) {
	e := base()
	// A ordem informada não importa; o percentual incide sobre o salário vigente.
	e.Aumentos = []Aumento{{Mes: 10, Percentual: 10}, {Mes: 4, Salario: 8000}}
	r, err := Calcular(e)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Trechos) != 3 || r.Trechos[0].Salario != 7000 || r.Trechos[1].Salario != 8000 || r.Trechos[2].Salario != 8800 {
		t.Fatalf("trechos %+v", r.Trechos)
	}
	// (7.000×3 + 8.000×6 + 8.800×3) × 1,66 / 12 = 13.197
	if !quase(r.Bruto, 13197) {
		t.Errorf("bruto %.2f", r.Bruto)
	}
	soma := 0.0
	for _, tr := range r.Trechos {
		soma += tr.Bruto
	}
	if !quase(soma, r.Bruto) {
		t.Errorf("soma dos trechos %.2f ≠ bruto %.2f", soma, r.Bruto)
	}
}

func TestAumentoComMesesParciais(t *testing.T) {
	e := base()
	e.Meses = 8 // padrão: maio a dezembro
	e.Aumentos = []Aumento{{Mes: 3, Salario: 7500}, {Mes: 9, Salario: 9000}}
	r, err := Calcular(e)
	if err != nil {
		t.Fatal(err)
	}
	if r.Inicio != 5 || r.Fim != 12 || len(r.Trechos) != 2 || r.Trechos[0] != (Trecho{5, 8, 4, 7500, 4150}) || r.Trechos[1] != (Trecho{9, 12, 4, 9000, 4980}) {
		t.Errorf("período %d–%d, trechos %+v", r.Inicio, r.Fim, r.Trechos)
	}

	// Trabalhou de janeiro a agosto: o aumento de setembro não entra.
	e.Inicio = 1
	r, _ = Calcular(e)
	if r.Fim != 8 || len(r.Trechos) != 2 || r.Trechos[1].Salario != 7500 {
		t.Errorf("jan–ago: fim %d, trechos %+v", r.Fim, r.Trechos)
	}
	e.Criterio = "final"
	r, _ = Calcular(e)
	if r.SalarioReferencia != 7500 {
		t.Errorf("salário final de quem saiu em agosto: %.2f", r.SalarioReferencia)
	}

	e.Inicio = 6
	if _, err := Calcular(e); !errors.Is(err, ErrPeriodo) {
		t.Errorf("8 meses a partir de junho: erro = %v", err)
	}
}

func TestParcelaFixaNaoDependeDoCriterio(t *testing.T) {
	e := base()
	e.Fixo = 3000
	e.Meses = 6
	e.Aumentos = []Aumento{{Mes: 10, Salario: 8000}}
	// jul–set 7.000, out–dez 8.000: (21.000 + 24.000) × 1,66/12 = 6.225 + fixo 1.500
	r, _ := Calcular(e)
	if !quase(r.Bruto, 7725) {
		t.Errorf("proporcional com fixo: %.2f", r.Bruto)
	}
	e.Criterio = "final"
	r, _ = Calcular(e)
	// 8.000 × 1,66 × 6/12 = 6.640 + 1.500
	if !quase(r.Bruto, 8140) {
		t.Errorf("final com fixo: %.2f", r.Bruto)
	}
}

func TestAumentosInvalidos(t *testing.T) {
	casos := map[string][]Aumento{
		"mês zero":           {{Mes: 0, Salario: 8000}},
		"mês 13":             {{Mes: 13, Salario: 8000}},
		"sem valor":          {{Mes: 7}},
		"salário e %":        {{Mes: 7, Salario: 8000, Percentual: 10}},
		"mesmo mês":          {{Mes: 7, Salario: 8000}, {Mes: 7, Salario: 9000}},
		"negativo":           {{Mes: 7, Salario: -1}},
		"redução total (-%)": {{Mes: 7, Percentual: -100}},
	}
	for nome, aumentos := range casos {
		e := base()
		e.Aumentos = aumentos
		if _, err := Calcular(e); err == nil {
			t.Errorf("%s: deveria falhar", nome)
		}
	}
	if _, err := Calcular(Entrada{Bruto: 1000, Aumentos: []Aumento{{Mes: 7, Salario: 1}}}); !errors.Is(err, ErrAumentoBruto) {
		t.Errorf("aumento com bruto: %v", err)
	}
}

func TestInterpretarMesEAumento(t *testing.T) {
	meses := map[string]int{"1": 1, "12": 12, "jul": 7, "Julho": 7, "mar": 3, "março": 3, "marco": 3, " set ": 9, "dez": 12}
	for texto, quer := range meses {
		if got, err := InterpretarMes(texto); err != nil || got != quer {
			t.Errorf("InterpretarMes(%q) = %d, %v", texto, got, err)
		}
	}
	for _, ruim := range []string{"0", "13", "ju", "xyz", "", "ma"} {
		if _, err := InterpretarMes(ruim); err == nil {
			t.Errorf("InterpretarMes(%q) deveria falhar", ruim)
		}
	}
	aumentos := map[string]Aumento{
		"7:8500":        {Mes: 7, Salario: 8500},
		"jul:8.500,00":  {Mes: 7, Salario: 8500},
		"jul: R$ 8.500": {Mes: 7, Salario: 8500},
		"10:10%":        {Mes: 10, Percentual: 10},
		"out:+7,5%":     {Mes: 10, Percentual: 7.5},
	}
	for texto, quer := range aumentos {
		if got, err := InterpretarAumento(texto); err != nil || got != quer {
			t.Errorf("InterpretarAumento(%q) = %+v, %v", texto, got, err)
		}
	}
	for _, ruim := range []string{"8500", "7:", "7:abc", "7:0", "x:8500", "7:-5"} {
		if _, err := InterpretarAumento(ruim); err == nil {
			t.Errorf("InterpretarAumento(%q) deveria falhar", ruim)
		}
	}
	lista, err := InterpretarAumentos("4:8000; out:10% ;")
	if err != nil || len(lista) != 2 || lista[1].Percentual != 10 {
		t.Errorf("lista: %+v, %v", lista, err)
	}
	if _, err := InterpretarAumentos(" ; "); err == nil {
		t.Error("lista vazia deveria falhar")
	}
	if NomeMes(3) != "março" || AbrevMes(3) != "mar" || AbrevMes(12) != "dez" {
		t.Error("nomes de mês")
	}
}
