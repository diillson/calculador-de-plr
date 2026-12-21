package cli

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/diillson/calculador-de-plr/internal/plr"
)

type paleta struct{ ativa bool }

func novaPaleta(cor bool) paleta { return paleta{ativa: cor} }

func (p paleta) pintar(codigo, s string) string {
	if !p.ativa {
		return s
	}
	return "\x1b[" + codigo + "m" + s + "\x1b[0m"
}

func (p paleta) titulo(s string) string   { return p.pintar("1;36", s) }
func (p paleta) marca(s string) string    { return p.pintar("35", s) }
func (p paleta) fraco(s string) string    { return p.pintar("2", s) }
func (p paleta) valor(s string) string    { return p.pintar("1", s) }
func (p paleta) destaque(s string) string { return p.pintar("1;32", s) }
func (p paleta) alerta(s string) string   { return p.pintar("33", s) }
func (p paleta) erro(s string) string     { return p.pintar("1;31", s) }

const larguraRotulo = 30

// linha imprime "   Rótulo ........... valor" com pontilhado alinhado.
func linha(amb *Ambiente, p paleta, rotulo, valor string) {
	pontos := larguraRotulo - utf8.RuneCountInString(rotulo)
	if pontos < 2 {
		pontos = 2
	}
	amb.printf("   %s %s %s\n", rotulo, p.fraco(strings.Repeat(".", pontos)), valor)
}

func separador(amb *Ambiente, p paleta) {
	amb.printf("   %s\n", p.fraco(strings.Repeat("─", 48)))
}

func ordinal(n int) string { return fmt.Sprintf("%dª", n) }

func imprimirResultado(amb *Ambiente, r plr.Resultado) {
	p := novaPaleta(amb.Cor)
	e := r.Entrada

	amb.printf("\n %s %s\n", p.marca("▍"), p.titulo("CALCULADOR DE PLR"))
	amb.printf("   %s\n\n", p.fraco("Tabela IR-PLR: "+r.Tabela.Nome+" · "+r.Tabela.BaseLegal))

	if e.Bruto > 0 {
		linha(amb, p, "PLR bruta informada", plr.Moeda(r.Bruto))
	} else {
		linha(amb, p, "Salário", plr.Moeda(e.Salario))
		linha(amb, p, "Multiplicador", plr.Enxuto(e.Multiplicador)+"×")
		imprimirParticipacao(amb, p, r)
		meses := fmt.Sprintf("%d/12", e.Meses)
		if e.Meses < 12 {
			meses += " · " + periodo(r.Inicio, r.Fim)
		}
		linha(amb, p, "Meses trabalhados", meses)
		imprimirAumento(amb, p, r)
		if e.Fixo > 0 {
			linha(amb, p, "Parcela fixa", plr.Moeda(e.Fixo))
		}
	}
	if e.JaRecebido > 0 {
		linha(amb, p, "PLR já recebida no ano", plr.Moeda(e.JaRecebido))
	}
	if e.Pensao > 0 {
		linha(amb, p, "Pensão alimentícia", plr.Moeda(e.Pensao))
	}
	separador(amb, p)

	linha(amb, p, "PLR bruta", p.valor(plr.Moeda(r.Bruto)))
	if r.BaseCalculo != r.Bruto {
		linha(amb, p, "Base de cálculo (ano)", plr.Moeda(r.BaseCalculo))
	}
	faixa := ordinal(r.Faixa) + " · " + plr.Percentual(r.Aliquota)
	if r.Aliquota == 0 {
		faixa = ordinal(r.Faixa) + " · isenta"
	}
	linha(amb, p, "Faixa", faixa)
	linha(amb, p, "Parcela a deduzir", plr.Moeda(r.Deducao))
	if e.IRRetido > 0 || e.JaRecebido > 0 {
		linha(amb, p, "IR total do ano", plr.Moeda(r.ImpostoAno))
		linha(amb, p, "IR já retido", plr.Moeda(e.IRRetido))
	}
	linha(amb, p, "Imposto de renda retido", p.alerta(plr.Moeda(r.Imposto)))
	linha(amb, p, "Alíquota efetiva", plr.Percentual(r.AliquotaEfetiva))
	separador(amb, p)

	linha(amb, p, "PLR LÍQUIDA", p.destaque(plr.Moeda(r.Liquido)))
	if e.Pensao > 0 {
		linha(amb, p, "Líquida após pensão", p.destaque(plr.Moeda(r.LiquidoAposPensao)))
	}
	imprimirAlternativas(amb, p, r)
	amb.printf("\n   %s\n", p.fraco("Memória de cálculo: "+r.Formula))
	if r.Proxima != nil {
		amb.printf("   %s\n", p.fraco(fmt.Sprintf("Faltam %s na base para a faixa de %s.",
			plr.Moeda(r.Proxima.Falta), plr.Percentual(r.Proxima.Aliquota))))
	}
	amb.printf("\n")
}

// imprimirParticipacao mostra a participação total ou, quando as metas foram
// informadas separadas, quanto cada uma soma até o valor final.
func imprimirParticipacao(amb *Ambiente, p paleta, r plr.Resultado) {
	if len(r.Metas) == 0 {
		linha(amb, p, "Participação", plr.Percentual(r.ParticipacaoPct))
		return
	}
	linha(amb, p, "Participação", fmt.Sprintf("%s · soma de %d %s", plr.Percentual(r.ParticipacaoPct), len(r.Metas), plural(len(r.Metas), "meta", "metas")))
	for i, m := range r.Metas {
		nome := m.Nome
		if nome == "" {
			nome = fmt.Sprintf("Meta %d", i+1)
		}
		valor := plr.Percentual(m.Pontos)
		if m.Peso > 0 {
			valor += p.fraco(fmt.Sprintf("  ←  peso %s × %s atingido", plr.Percentual(m.Peso), plr.Percentual(m.Atingimento)))
		}
		linha(amb, p, "  "+nome, valor)
	}
}

func periodo(de, ate int) string {
	if de == ate {
		return plr.AbrevMes(de)
	}
	return plr.AbrevMes(de) + " a " + plr.AbrevMes(ate)
}

// imprimirAumento mostra o histórico de salário e a conta de cada trecho
// quando houve aumento dentro do ano.
func imprimirAumento(amb *Ambiente, p paleta, r plr.Resultado) {
	if len(r.Entrada.Aumentos) == 0 {
		return
	}
	linha(amb, p, "Critério do salário", plr.DescreverCriterio(r.Criterio))
	for _, t := range r.Trechos {
		rotulo := fmt.Sprintf("  %s (%d %s)", periodo(t.De, t.Ate), t.Meses, plural(t.Meses, "mês", "meses"))
		valor := plr.Moeda(t.Salario)
		if r.Criterio == plr.CriterioProporcional {
			valor += p.fraco("  →  " + plr.Moeda(t.Bruto))
		}
		linha(amb, p, rotulo, valor)
	}
	if r.Criterio != plr.CriterioProporcional {
		linha(amb, p, "Salário considerado", p.valor(plr.Moeda(r.SalarioReferencia)))
	}
}

func plural(n int, um, varios string) string {
	if n == 1 {
		return um
	}
	return varios
}

// imprimirAlternativas compara o líquido em cada critério de salário.
func imprimirAlternativas(amb *Ambiente, p paleta, r plr.Resultado) {
	if len(r.Alternativas) < 2 {
		return
	}
	amb.printf("\n   %s\n", p.fraco("Como ficaria em cada critério (confira qual o seu acordo usa):"))
	for _, a := range r.Alternativas {
		marca, valor := " ", plr.Moeda(a.Liquido)+p.fraco(" líquidos  ·  "+plr.Moeda(a.Bruto)+" brutos")
		if a.Escolhida {
			marca = p.marca("●")
		}
		amb.printf("   %s %s %s\n", marca, preencher(a.Descricao, 40), valor)
	}
}

func imprimirTabela(amb *Ambiente, t plr.Tabela) {
	p := novaPaleta(amb.Cor)
	nome := t.Nome
	if t.Atual {
		nome += "  " + p.destaque("● em vigor")
	}
	amb.printf("\n %s %s %s\n", p.marca("▍"), p.titulo(t.ID), nome)
	amb.printf("   %s\n\n", p.fraco(t.Vigencia+" · "+t.BaseLegal))
	amb.printf("   %s\n", p.fraco(fmt.Sprintf("%-34s %9s %14s", "PLR anual", "Alíquota", "Deduzir")))

	piso := 0.0
	for _, f := range t.Faixas {
		var intervalo string
		switch {
		case f.Ate == 0:
			intervalo = "Acima de " + plr.Moeda(piso)
		case piso == 0:
			intervalo = "Até " + plr.Moeda(f.Ate)
		default:
			intervalo = plr.Moeda(piso+0.01) + " a " + plr.Moeda(f.Ate)
		}
		aliquota := plr.Percentual(f.Aliquota)
		if f.Aliquota == 0 {
			aliquota = "isento"
		}
		amb.printf("   %s %s %s\n",
			preencher(intervalo, 34), alinharDireita(aliquota, 9), alinharDireita(plr.Moeda(f.Deducao), 14))
		piso = f.Ate
	}
	amb.printf("\n")
}

func preencher(s string, largura int) string {
	if n := largura - utf8.RuneCountInString(s); n > 0 {
		return s + strings.Repeat(" ", n)
	}
	return s
}

func alinharDireita(s string, largura int) string {
	if n := largura - utf8.RuneCountInString(s); n > 0 {
		return strings.Repeat(" ", n) + s
	}
	return s
}

// printf escreve na saída. Falha de escrita no terminal não tem tratamento
// útil aqui, por isso o erro é descartado de propósito.
func (a *Ambiente) printf(formato string, args ...any) {
	_, _ = fmt.Fprintf(a.Saida, formato, args...)
}

func (a *Ambiente) eprintf(formato string, args ...any) {
	_, _ = fmt.Fprintf(a.Erro, formato, args...)
}
