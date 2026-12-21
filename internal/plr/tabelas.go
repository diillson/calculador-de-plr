// Package plr contém o núcleo de cálculo da PLR (Participação nos Lucros ou
// Resultados) e do imposto de renda retido na fonte sobre ela.
//
// O pacote é puro: não lê entrada, não escreve saída e não depende de nada
// além da biblioteca padrão. A CLI e a versão web (WebAssembly) usam
// exatamente este mesmo código.
package plr

import (
	"fmt"
	"strings"
)

// Faixa é uma linha da tabela progressiva anual exclusiva da PLR.
type Faixa struct {
	// Ate é o limite superior da faixa em reais. Zero significa "sem limite"
	// (última faixa).
	Ate float64 `json:"ate"`
	// Aliquota em pontos percentuais (7.5 = 7,5%).
	Aliquota float64 `json:"aliquota"`
	// Deducao é a parcela a deduzir do imposto, em reais.
	Deducao float64 `json:"deducao"`
}

// Tabela é uma vigência da tabela de tributação exclusiva na fonte da PLR
// (anexo da Lei 10.101/2000).
type Tabela struct {
	ID        string   `json:"id"`
	Nome      string   `json:"nome"`
	Vigencia  string   `json:"vigencia"`
	BaseLegal string   `json:"baseLegal"`
	Atual     bool     `json:"atual"`
	Apelidos  []string `json:"apelidos,omitempty"`
	Faixas    []Faixa  `json:"faixas"`
}

// IDTabelaAtual identifica a tabela em vigor.
const IDTabelaAtual = "2025-05"

// Tabelas devolve todas as vigências conhecidas, da mais recente para a mais
// antiga. A primeira é a tabela em vigor.
//
// Fonte: Receita Federal / Lei 10.101/2000, art. 3º, § 11 e anexo. A Lei
// 15.270/2025 (isenção até R$ 5.000 mensais a partir de 2026) alterou apenas
// as tabelas mensal e anual dos rendimentos comuns; a tabela exclusiva da PLR
// continua sendo a de maio/2025.
func Tabelas() []Tabela {
	return []Tabela{
		{
			ID:        IDTabelaAtual,
			Nome:      "A partir de maio/2025",
			Vigencia:  "PLR paga de 01/05/2025 em diante (vigente em 2026)",
			BaseLegal: "MP 1.294/2025, convertida na Lei 15.191/2025",
			Atual:     true,
			Apelidos:  []string{"atual", "maio-mais", "2025", "2026"},
			Faixas: []Faixa{
				{Ate: 8214.40},
				{Ate: 9922.28, Aliquota: 7.5, Deducao: 616.08},
				{Ate: 13167.00, Aliquota: 15, Deducao: 1360.25},
				{Ate: 16380.38, Aliquota: 22.5, Deducao: 2347.78},
				{Aliquota: 27.5, Deducao: 3166.80},
			},
		},
		{
			ID:        "2024-02",
			Nome:      "Fevereiro/2024 a abril/2025",
			Vigencia:  "PLR paga de 01/02/2024 a 30/04/2025",
			BaseLegal: "MP 1.206/2024, convertida na Lei 14.848/2024",
			Apelidos:  []string{"jan-abr", "2024"},
			Faixas: []Faixa{
				{Ate: 7640.80},
				{Ate: 9922.28, Aliquota: 7.5, Deducao: 573.06},
				{Ate: 13167.00, Aliquota: 15, Deducao: 1317.23},
				{Ate: 16380.38, Aliquota: 22.5, Deducao: 2304.76},
				{Aliquota: 27.5, Deducao: 3123.78},
			},
		},
		{
			ID:        "2023-05",
			Nome:      "Maio/2023 a janeiro/2024",
			Vigencia:  "PLR paga de 01/05/2023 a 31/01/2024",
			BaseLegal: "MP 1.171/2023, convertida na Lei 14.663/2023",
			Apelidos:  []string{"2023"},
			Faixas: []Faixa{
				{Ate: 7407.11},
				{Ate: 9922.28, Aliquota: 7.5, Deducao: 555.53},
				{Ate: 13167.00, Aliquota: 15, Deducao: 1299.70},
				{Ate: 16380.38, Aliquota: 22.5, Deducao: 2287.23},
				{Aliquota: 27.5, Deducao: 3106.25},
			},
		},
	}
}

// TabelaAtual devolve a tabela em vigor.
func TabelaAtual() Tabela {
	return Tabelas()[0]
}

// BuscarTabela localiza uma tabela pelo ID ou por um apelido ("atual",
// "maio-mais", "jan-abr", "2024"...). Texto vazio devolve a tabela em vigor.
func BuscarTabela(chave string) (Tabela, error) {
	chave = strings.ToLower(strings.TrimSpace(chave))
	if chave == "" {
		return TabelaAtual(), nil
	}
	todas := Tabelas()
	for _, t := range todas {
		if t.ID == chave {
			return t, nil
		}
		for _, a := range t.Apelidos {
			if a == chave {
				return t, nil
			}
		}
	}
	ids := make([]string, 0, len(todas))
	for _, t := range todas {
		ids = append(ids, t.ID)
	}
	return Tabela{}, fmt.Errorf("tabela %q desconhecida (use: atual, %s)", chave, strings.Join(ids, ", "))
}

// faixaDe devolve o índice da faixa em que a base de cálculo se enquadra.
func (t Tabela) faixaDe(base float64) int {
	for i, f := range t.Faixas {
		if f.Ate == 0 || base <= f.Ate {
			return i
		}
	}
	return len(t.Faixas) - 1
}

// LimiteIsencao devolve o teto da faixa isenta.
func (t Tabela) LimiteIsencao() float64 {
	return t.Faixas[0].Ate
}
