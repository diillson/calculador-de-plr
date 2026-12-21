package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/diillson/calculador-de-plr/internal/plr"
)

func rodar(t *testing.T, entrada string, args ...string) (string, int) {
	t.Helper()
	var saida bytes.Buffer
	codigo := Executar(Ambiente{
		Entrada:    strings.NewReader(entrada),
		Saida:      &saida,
		Erro:       &saida,
		Interativo: entrada != "",
		Versao:     "9.9.9",
	}, args)
	return saida.String(), codigo
}

func contem(t *testing.T, saida string, trechos ...string) {
	t.Helper()
	for _, trecho := range trechos {
		if !strings.Contains(saida, trecho) {
			t.Errorf("saída não contém %q:\n%s", trecho, saida)
		}
	}
}

func TestFlagsClassicas(t *testing.T) {
	saida, codigo := rodar(t, "", "-s", "7000", "-m", "2", "-p", "83", "-t", "12")
	if codigo != 0 {
		t.Fatalf("código %d:\n%s", codigo, saida)
	}
	contem(t, saida, "R$ 11.620,00", "3ª · 15%", "R$ 1.360,25", "R$ 382,75", "R$ 11.237,25", "A partir de maio/2025")
	if strings.Contains(saida, "\x1b[") {
		t.Error("sem cor não deve haver sequências ANSI")
	}
}

func TestNumerosBrasileirosEFlagsLongas(t *testing.T) {
	saida, codigo := rodar(t, "", "--salario", "7.000,00", "--multiplicador", "2,0", "--participacao", "0,83", "--meses", "12")
	if codigo != 0 {
		t.Fatalf("código %d:\n%s", codigo, saida)
	}
	contem(t, saida, "R$ 11.237,25")
}

func TestPeriodoAntigoContinuaFuncionando(t *testing.T) {
	saida, codigo := rodar(t, "", "-s", "7000", "-m", "2", "-p", "83", "-t", "12", "--periodo", "jan-abr")
	if codigo != 0 {
		t.Fatalf("código %d:\n%s", codigo, saida)
	}
	contem(t, saida, "Fevereiro/2024 a abril/2025", "R$ 425,77", "R$ 11.194,23")

	if _, codigo := rodar(t, "", "--bruto", "1000", "--periodo", "jan-abr", "--tabela", "atual"); codigo == 0 {
		t.Error("--periodo e --tabela juntos deveriam falhar")
	}
}

func TestJSON(t *testing.T) {
	saida, codigo := rodar(t, "", "--bruto", "20000", "--ja-recebido", "5000", "--ir-retido", "100", "--pensao", "1000", "--json")
	if codigo != 0 {
		t.Fatalf("código %d:\n%s", codigo, saida)
	}
	var r plr.Resultado
	if err := json.Unmarshal([]byte(saida), &r); err != nil {
		t.Fatalf("JSON inválido: %v\n%s", err, saida)
	}
	// base 24.000 → 27,5% − 3.166,80 = 3.433,20; menos 100 já retidos.
	if r.BaseCalculo != 24000 || r.ImpostoAno != 3433.20 || r.Imposto != 3333.20 || r.Liquido != 16666.80 || r.LiquidoAposPensao != 15666.80 {
		t.Errorf("resultado inesperado: %+v", r)
	}
}

func TestErrosDeValidacao(t *testing.T) {
	casos := [][]string{
		{"-s", "0", "-m", "2", "-p", "80"},
		{"-s", "1000", "-m", "2", "-p", "80", "-t", "13"},
		{"-s", "abc"},
		{"--bruto", "1000", "--tabela", "1999"},
		{"--bruto", "-5"},
		{"--nao-existe"},
		{"argumento-solto"},
	}
	for _, args := range casos {
		if saida, codigo := rodar(t, "", args...); codigo != 1 || !strings.Contains(saida, "erro:") {
			t.Errorf("%v: código %d, saída:\n%s", args, codigo, saida)
		}
	}
}

func TestSemFlagsESemPessoaMostraAjuda(t *testing.T) {
	saida, codigo := rodar(t, "")
	if codigo != 0 {
		t.Fatalf("código %d", codigo)
	}
	contem(t, saida, "Uso:", "Exemplos:", "Opções:", "--salario", "--tabela")
}

func TestModoInterativo(t *testing.T) {
	// Resposta inválida é perguntada de novo; "IR já retido" só aparece
	// quando há PLR já recebida.
	saida, codigo := rodar(t, "7.000\n2\nabc\n83\n15\n12\n\n\n\n2\n")
	if codigo != 0 {
		t.Fatalf("código %d:\n%s", codigo, saida)
	}
	contem(t, saida, "Salário base:", "não é um número válido", "meses trabalhados deve estar entre 1 e 12",
		"Fevereiro/2024 a abril/2025", "R$ 11.194,23")
	if strings.Contains(saida, "IR já retido sobre ela") {
		t.Error("não deveria perguntar o IR retido sem PLR já recebida")
	}

	saida, codigo = rodar(t, "7000\n2\n83\n12\n\n8000\n0\n\n\n")
	if codigo != 0 {
		t.Fatalf("código %d:\n%s", codigo, saida)
	}
	contem(t, saida, "IR já retido sobre ela", "PLR já recebida no ano", "R$ 19.620,00")

	saida, codigo = rodar(t, "7000\n2\n")
	if codigo != 1 {
		t.Errorf("entrada interrompida deveria falhar:\n%s", saida)
	}
	contem(t, saida, "entrada encerrada")
}

func TestComandoTabela(t *testing.T) {
	saida, codigo := rodar(t, "", "tabela")
	if codigo != 0 {
		t.Fatalf("código %d:\n%s", codigo, saida)
	}
	contem(t, saida, "2025-05", "2024-02", "2023-05", "● em vigor", "Até R$ 8.214,40", "Acima de R$ 16.380,38", "R$ 3.166,80")

	saida, _ = rodar(t, "", "tabela", "jan-abr")
	contem(t, saida, "Até R$ 7.640,80")
	if strings.Contains(saida, "8.214,40") {
		t.Error("tabela jan-abr não deve mostrar a tabela atual")
	}

	saida, _ = rodar(t, "", "tabela", "atual", "--json")
	var tabelas []plr.Tabela
	if err := json.Unmarshal([]byte(saida), &tabelas); err != nil || len(tabelas) != 1 || tabelas[0].ID != plr.IDTabelaAtual {
		t.Errorf("JSON da tabela: %v\n%s", err, saida)
	}
}

func TestVersaoECor(t *testing.T) {
	saida, _ := rodar(t, "", "--version")
	if strings.TrimSpace(saida) != Nome+" 9.9.9" {
		t.Errorf("versão: %q", saida)
	}
	saida, _ = rodar(t, "", "--bruto", "1000", "--cor", "sempre")
	if !strings.Contains(saida, "\x1b[") {
		t.Error("--cor sempre deveria colorir")
	}
}

func TestPerguntasApontamParaFlagsReais(t *testing.T) {
	cmd := novoComando(&Ambiente{})
	for _, q := range Perguntas() {
		if cmd.Flags().Lookup(q.Flag) == nil {
			t.Errorf("pergunta usa flag inexistente: %s", q.Flag)
		}
		if q.Depende != "" && cmd.Flags().Lookup(q.Depende) == nil {
			t.Errorf("pergunta depende de flag inexistente: %s", q.Depende)
		}
	}
	for i, tab := range plr.Tabelas() {
		id, err := ResolverEscolhaTabela(string(rune('1' + i)))
		if err != nil || id != tab.ID {
			t.Errorf("escolha %d → %q, %v; quer %s", i+1, id, err, tab.ID)
		}
	}
}

func TestValidarResposta(t *testing.T) {
	if arg, valor, err := ValidarResposta("salario", " 7.000,50 "); err != nil || arg != "7.000,50" || valor != 7000.5 {
		t.Errorf("salario: %q %v %v", arg, valor, err)
	}
	if arg, valor, err := ValidarResposta("meses", "6"); err != nil || arg != "6" || valor != 6 {
		t.Errorf("meses: %q %v %v", arg, valor, err)
	}
	if arg, _, err := ValidarResposta("tabela", "2"); err != nil || arg != "2024-02" {
		t.Errorf("tabela: %q %v", arg, err)
	}
	for flag, ruim := range map[string]string{"salario": "0", "meses": "13", "tabela": "9", "pensao": "-1", "inexistente": "1"} {
		if _, _, err := ValidarResposta(flag, ruim); err == nil {
			t.Errorf("%s=%q deveria falhar", flag, ruim)
		}
	}
}

func TestAumentoPelaLinhaDeComando(t *testing.T) {
	saida, codigo := rodar(t, "", "-s", "7000", "-m", "2", "-p", "83", "--aumento", "jul:8500")
	if codigo != 0 {
		t.Fatalf("código %d:\n%s", codigo, saida)
	}
	contem(t, saida, "Proporcional aos meses de cada salário", "jan a jun (6 meses)", "R$ 5.810,00", "jul a dez (6 meses)",
		"R$ 7.055,00", "R$ 12.865,00", "R$ 12.295,50", "Como ficaria em cada critério", "R$ 13.283,03 líquidos")

	saida, _ = rodar(t, "", "-s", "7000", "-m", "2", "-p", "83", "--aumento", "7:8500", "--criterio", "final")
	contem(t, saida, "Salário considerado", "R$ 14.110,00", "R$ 13.283,03")

	// Vários aumentos (flag repetida e lista com ponto e vírgula) e meses parciais.
	saida, codigo = rodar(t, "", "-s", "7000", "-m", "2", "-p", "83", "-t", "8", "--aumento", "7:10%", "--aumento", "out:9.000", "--json")
	var r plr.Resultado
	if err := json.Unmarshal([]byte(saida), &r); err != nil || codigo != 0 {
		t.Fatalf("JSON: %v\n%s", err, saida)
	}
	if r.Inicio != 5 || len(r.Trechos) != 3 || r.Trechos[1].Salario != 7700 || r.Trechos[2].Salario != 9000 || len(r.Alternativas) != 2 {
		t.Errorf("resultado: %+v", r)
	}
	saida, _ = rodar(t, "", "-s", "7000", "-m", "2", "-p", "83", "-t", "8", "--aumento", "7:10%; out:9.000", "--json")
	var r2 plr.Resultado
	if err := json.Unmarshal([]byte(saida), &r2); err != nil || r2.Bruto != r.Bruto || r2.Liquido != r.Liquido {
		t.Errorf("lista com ponto e vírgula deveria dar o mesmo resultado: %v, %.2f ≠ %.2f", err, r2.Bruto, r.Bruto)
	}

	for _, args := range [][]string{
		{"-s", "7000", "-m", "2", "-p", "83", "--aumento", "8500"},
		{"-s", "7000", "-m", "2", "-p", "83", "--aumento", "13:8500"},
		{"-s", "7000", "-m", "2", "-p", "83", "--criterio", "xpto"},
		{"-s", "7000", "-m", "2", "-p", "83", "-t", "6", "--inicio", "9"},
		{"--bruto", "9000", "--aumento", "7:8500"},
	} {
		if saida, codigo := rodar(t, "", args...); codigo != 1 {
			t.Errorf("%v deveria falhar:\n%s", args, saida)
		}
	}
}

func TestAumentoNoModoInterativo(t *testing.T) {
	saida, codigo := rodar(t, "7000\n2\n83\n12\nxx\njul:8500\n2\n\n\n\n")
	if codigo != 0 {
		t.Fatalf("código %d:\n%s", codigo, saida)
	}
	contem(t, saida, "Teve aumento no ano?", "inválido", "O acordo usa:", "Salário do último mês trabalhado", "R$ 13.283,03")

	// Sem aumento, a pergunta do critério não aparece.
	saida, _ = rodar(t, "7000\n2\n83\n12\n\n\n\n\n")
	if strings.Contains(saida, "O acordo usa:") {
		t.Error("não deveria perguntar o critério sem aumento")
	}

	if arg, valor, err := ValidarResposta("aumento", "jul:10%"); err != nil || arg != "jul:10%" || valor != 1 {
		t.Errorf("validar aumento: %q %v %v", arg, valor, err)
	}
	if arg, _, err := ValidarResposta("criterio", "2"); err != nil || arg != "final" {
		t.Errorf("validar critério: %q %v", arg, err)
	}
}

func TestMetasPelaLinhaDeComando(t *testing.T) {
	saida, codigo := rodar(t, "", "-s", "7000", "-m", "2", "--meta", "lucro:40", "--meta", "vendas:25; qualidade:20x90")
	if codigo != 0 {
		t.Fatalf("código %d:\n%s", codigo, saida)
	}
	contem(t, saida, "83% · soma de 3 metas", "lucro", "40%", "18%", "peso 20% × 90% atingido",
		"R$ 11.620,00", "R$ 11.237,25", "Memória de cálculo: PLR = salário × multiplicador × soma das metas")

	saida, codigo = rodar(t, "", "-s", "7000", "-m", "2", "-p", "83", "--meta", "lucro:40")
	if codigo == 0 {
		t.Fatalf("participação total com metas deveria falhar:\n%s", saida)
	}
	contem(t, saida, "não as duas")

	saida, codigo = rodar(t, "", "-s", "7000", "-m", "2", "--meta", "lucro")
	if codigo == 0 {
		t.Fatalf("meta sem valor deveria falhar:\n%s", saida)
	}
	contem(t, saida, "NOME:PONTOS")
}

func TestMetasNoModoInterativo(t *testing.T) {
	// Enter na participação total leva à pergunta das metas.
	saida, codigo := rodar(t, "7000\n2\n\nmeta ruim\nlucro:40; vendas:43\n12\n\n\n\n\n")
	if codigo != 0 {
		t.Fatalf("código %d:\n%s", codigo, saida)
	}
	contem(t, saida, "Metas separadas por", "NOME:PONTOS (lucro:40)", "83% · soma de 2 metas", "R$ 11.237,25")
}

func TestValidarRespostaDeMeta(t *testing.T) {
	arg, valor, err := ValidarResposta("meta", " lucro:40; vendas:43 ")
	if err != nil || arg != "lucro:40; vendas:43" || valor != 1 {
		t.Errorf("ValidarResposta = %q, %v, %v", arg, valor, err)
	}
	if _, _, err := ValidarResposta("meta", "lucro:0"); err == nil {
		t.Error("metas que somam zero deveriam ser recusadas")
	}
}
