package plr

import (
	"errors"
	"math"
	"testing"
)

func quase(a, b float64) bool { return math.Abs(a-b) < 0.005 }

func TestBruta(t *testing.T) {
	casos := []struct {
		nome    string
		entrada Entrada
		quer    float64
		erro    error
	}{
		{"fração", Entrada{Salario: 10000, Multiplicador: 2, Participacao: 0.8, Meses: 12}, 16000, nil},
		{"percentual", Entrada{Salario: 7000, Multiplicador: 2, Participacao: 83, Meses: 12}, 11620, nil},
		{"meses parciais", Entrada{Salario: 5000, Multiplicador: 1.5, Participacao: 0.9, Meses: 6}, 3375, nil},
		{"100% como fração", Entrada{Salario: 3000, Multiplicador: 1, Participacao: 1, Meses: 12}, 3000, nil},
		{"acima de 100%", Entrada{Salario: 3000, Multiplicador: 1, Participacao: 120, Meses: 12}, 3600, nil},
		{"parcela fixa proporcional", Entrada{Salario: 6000, Multiplicador: 1, Participacao: 100, Meses: 6, Fixo: 3000}, 4500, nil},
		{"bruto direto", Entrada{Bruto: 12345.678}, 12345.68, nil},
		{"salário zero", Entrada{Multiplicador: 2, Participacao: 80, Meses: 12}, 0, ErrSalario},
		{"salário negativo", Entrada{Salario: -1, Multiplicador: 2, Participacao: 80, Meses: 12}, 0, ErrNegativo},
		{"multiplicador zero", Entrada{Salario: 1000, Participacao: 80, Meses: 12}, 0, ErrMultiplicador},
		{"participação zero", Entrada{Salario: 1000, Multiplicador: 2, Meses: 12}, 0, ErrParticipacao},
		{"meses zero", Entrada{Salario: 1000, Multiplicador: 2, Participacao: 80}, 0, ErrMeses},
		{"meses 13", Entrada{Salario: 1000, Multiplicador: 2, Participacao: 80, Meses: 13}, 0, ErrMeses},
		{"NaN", Entrada{Salario: math.NaN(), Multiplicador: 2, Participacao: 80, Meses: 12}, 0, ErrNaoFinito},
		{"infinito", Entrada{Bruto: math.Inf(1)}, 0, ErrNaoFinito},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			got, err := Bruta(c.entrada)
			if !errors.Is(err, c.erro) {
				t.Fatalf("erro = %v, quer %v", err, c.erro)
			}
			if !quase(got, c.quer) {
				t.Errorf("bruta = %.2f, quer %.2f", got, c.quer)
			}
		})
	}
}

// Valores conferidos à mão: imposto = base × alíquota − parcela a deduzir.
func TestCalcularTabelaAtual(t *testing.T) {
	casos := []struct {
		bruto    float64
		faixa    int
		aliquota float64
		imposto  float64
	}{
		{5000, 1, 0, 0},
		{8214.40, 1, 0, 0},
		{8214.41, 2, 7.5, 0},
		{9000, 2, 7.5, 58.92},
		{9922.28, 2, 7.5, 128.09},
		{9922.29, 3, 15, 128.09},
		{11620, 3, 15, 382.75},
		{13167.00, 3, 15, 614.80},
		{13167.01, 4, 22.5, 614.80},
		{15000, 4, 22.5, 1027.22},
		{16380.38, 4, 22.5, 1337.81},
		{16380.39, 5, 27.5, 1337.81},
		{60000, 5, 27.5, 13333.20},
		{1000000, 5, 27.5, 271833.20},
	}
	for _, c := range casos {
		r, err := Calcular(Entrada{Bruto: c.bruto})
		if err != nil {
			t.Fatalf("bruto %.2f: %v", c.bruto, err)
		}
		if r.Tabela.ID != IDTabelaAtual {
			t.Fatalf("tabela padrão = %s, quer %s", r.Tabela.ID, IDTabelaAtual)
		}
		if r.Faixa != c.faixa || r.Aliquota != c.aliquota {
			t.Errorf("bruto %.2f: faixa %d (%.1f%%), quer %d (%.1f%%)", c.bruto, r.Faixa, r.Aliquota, c.faixa, c.aliquota)
		}
		if !quase(r.Imposto, c.imposto) {
			t.Errorf("bruto %.2f: imposto %.2f, quer %.2f", c.bruto, r.Imposto, c.imposto)
		}
		if !quase(r.Liquido, c.bruto-c.imposto) {
			t.Errorf("bruto %.2f: líquido %.2f, quer %.2f", c.bruto, r.Liquido, c.bruto-c.imposto)
		}
	}
}

func TestCalcularTabelasAnteriores(t *testing.T) {
	casos := []struct {
		tabela  string
		bruto   float64
		imposto float64
	}{
		{"2024-02", 7640.80, 0},
		{"2024-02", 11620, 425.77},
		{"jan-abr", 20000, 2376.22},
		{"2023-05", 7407.11, 0},
		{"2023-05", 11620, 443.30},
		{"2023", 20000, 2393.75},
		{"maio-mais", 20000, 2333.20},
		{"atual", 20000, 2333.20},
	}
	for _, c := range casos {
		r, err := Calcular(Entrada{Bruto: c.bruto, Tabela: c.tabela})
		if err != nil {
			t.Fatalf("%s %.2f: %v", c.tabela, c.bruto, err)
		}
		if !quase(r.Imposto, c.imposto) {
			t.Errorf("%s bruto %.2f: imposto %.2f, quer %.2f", c.tabela, c.bruto, r.Imposto, c.imposto)
		}
	}
	if _, err := Calcular(Entrada{Bruto: 1, Tabela: "1999"}); err == nil {
		t.Error("tabela desconhecida deveria falhar")
	}
}

// Toda tabela oficial é contínua: na virada de faixa o imposto não dá salto,
// e a parcela a deduzir é exatamente a que torna a tabela progressiva.
func TestTabelasSaoConsistentes(t *testing.T) {
	for _, tab := range Tabelas() {
		if tab.Faixas[0].Aliquota != 0 || tab.Faixas[len(tab.Faixas)-1].Ate != 0 {
			t.Errorf("%s: primeira faixa deve ser isenta e a última sem limite", tab.ID)
		}
		deducao := 0.0
		for i := 1; i < len(tab.Faixas); i++ {
			ant, f := tab.Faixas[i-1], tab.Faixas[i]
			if f.Aliquota <= ant.Aliquota || (f.Ate != 0 && f.Ate <= ant.Ate) {
				t.Errorf("%s: faixa %d fora de ordem", tab.ID, i+1)
			}
			deducao += ant.Ate * (f.Aliquota - ant.Aliquota) / 100
			if math.Abs(deducao-f.Deducao) > 0.011 {
				t.Errorf("%s: faixa %d com dedução %.2f, a tabela progressiva exige %.2f", tab.ID, i+1, f.Deducao, deducao)
			}
		}
	}
	if n := 0; true {
		for _, tab := range Tabelas() {
			if tab.Atual {
				n++
			}
		}
		if n != 1 || !Tabelas()[0].Atual {
			t.Errorf("deve haver exatamente uma tabela atual, e ela deve ser a primeira")
		}
	}
}

func TestComposicaoFechaComOImposto(t *testing.T) {
	for _, tab := range Tabelas() {
		for _, bruto := range []float64{0.01, 5000, 9000, 12000, 15000, 16380.39, 50000, 300000} {
			r, err := Calcular(Entrada{Bruto: bruto, Tabela: tab.ID})
			if err != nil {
				t.Fatal(err)
			}
			somaBase, somaImposto := 0.0, 0.0
			for _, p := range r.Composicao {
				somaBase += p.Base
				somaImposto += p.Imposto
			}
			if !quase(somaBase, r.BaseCalculo) {
				t.Errorf("%s %.2f: soma das bases %.2f ≠ base %.2f", tab.ID, bruto, somaBase, r.BaseCalculo)
			}
			if math.Abs(somaImposto-r.ImpostoAno) > 0.03 {
				t.Errorf("%s %.2f: soma por faixa %.2f ≠ imposto %.2f", tab.ID, bruto, somaImposto, r.ImpostoAno)
			}
		}
	}
}

func TestAcumuladoNoAno(t *testing.T) {
	// Antecipação de 8.000 (isenta) + segunda parcela de 12.000: o imposto
	// incide sobre 20.000 e é todo retido na segunda parcela.
	r, err := Calcular(Entrada{Bruto: 12000, JaRecebido: 8000})
	if err != nil {
		t.Fatal(err)
	}
	if !quase(r.BaseCalculo, 20000) || !quase(r.ImpostoAno, 2333.20) || !quase(r.Imposto, 2333.20) || !quase(r.Liquido, 9666.80) {
		t.Errorf("acumulado: %+v", r)
	}

	// Com imposto já retido, só a diferença é cobrada.
	r, _ = Calcular(Entrada{Bruto: 12000, JaRecebido: 10000, IRRetido: 139.75})
	if !quase(r.ImpostoAno, 2883.20) || !quase(r.Imposto, 2743.45) {
		t.Errorf("com IR retido: ano %.2f, parcela %.2f", r.ImpostoAno, r.Imposto)
	}

	// Retenção anterior maior que o devido não gera imposto negativo.
	r, _ = Calcular(Entrada{Bruto: 1000, JaRecebido: 1000, IRRetido: 500})
	if r.Imposto != 0 || !quase(r.Liquido, 1000) {
		t.Errorf("retido a maior: imposto %.2f, líquido %.2f", r.Imposto, r.Liquido)
	}

	// O imposto da parcela nunca passa do bruto dela.
	r, _ = Calcular(Entrada{Bruto: 100, JaRecebido: 100000})
	if r.Imposto > r.Bruto || r.Liquido < 0 {
		t.Errorf("imposto %.2f maior que o bruto %.2f", r.Imposto, r.Bruto)
	}
}

func TestPensaoReduzABase(t *testing.T) {
	r, err := Calcular(Entrada{Bruto: 20000, Pensao: 5000})
	if err != nil {
		t.Fatal(err)
	}
	// base 15.000 → 22,5% − 2.347,78 = 1.027,22
	if !quase(r.BaseCalculo, 15000) || !quase(r.Imposto, 1027.22) || !quase(r.Liquido, 18972.78) || !quase(r.LiquidoAposPensao, 13972.78) {
		t.Errorf("pensão: %+v", r)
	}
	if _, err := Calcular(Entrada{Bruto: 1000, Pensao: 1000.01}); !errors.Is(err, ErrPensao) {
		t.Errorf("pensão maior que o bruto: erro = %v", err)
	}
}

func TestProximaFaixaEAliquotaEfetiva(t *testing.T) {
	r, _ := Calcular(Entrada{Bruto: 11620})
	if r.Proxima == nil || !quase(r.Proxima.Falta, 1547.01) || r.Proxima.Aliquota != 22.5 {
		t.Errorf("próxima faixa: %+v", r.Proxima)
	}
	if !quase(r.AliquotaEfetiva, 3.29) {
		t.Errorf("alíquota efetiva %.2f, quer 3.29", r.AliquotaEfetiva)
	}
	r, _ = Calcular(Entrada{Bruto: 50000})
	if r.Proxima != nil {
		t.Errorf("última faixa não tem próxima: %+v", r.Proxima)
	}
	// O valor que "falta" leva exatamente à faixa seguinte.
	r, _ = Calcular(Entrada{Bruto: 9000})
	r2, _ := Calcular(Entrada{Bruto: 9000 + r.Proxima.Falta})
	if r2.Faixa != r.Faixa+1 {
		t.Errorf("somando o que falta: faixa %d, quer %d", r2.Faixa, r.Faixa+1)
	}
}

func TestLiquidoNuncaDiminuiQuandoOBrutoSobe(t *testing.T) {
	for _, tab := range Tabelas() {
		anterior := 0.0
		for bruto := 100.0; bruto <= 40000; bruto += 37.31 {
			r, err := Calcular(Entrada{Bruto: bruto, Tabela: tab.ID})
			if err != nil {
				t.Fatal(err)
			}
			if r.Liquido < anterior {
				t.Fatalf("%s: líquido caiu de %.2f para %.2f em bruto %.2f", tab.ID, anterior, r.Liquido, bruto)
			}
			anterior = r.Liquido
		}
	}
}
