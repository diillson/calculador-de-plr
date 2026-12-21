package plr

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
)

// Entrada reúne os dados de um cálculo.
//
// Há dois modos: informar Bruto diretamente, ou informar Salario,
// Multiplicador, Participacao e Meses para que a PLR bruta seja calculada por
// salário × multiplicador × participação × meses/12 (+ Fixo).
type Entrada struct {
	Salario       float64 `json:"salario"`
	Multiplicador float64 `json:"multiplicador"`
	// Participacao aceita percentual (83 = 83%) ou fração (0.83 = 83%).
	// Valores até 1 são tratados como fração.
	Participacao float64 `json:"participacao"`
	// Metas detalha a participação meta por meta: a participação final é a
	// soma dos pontos de cada uma. Não combine com Participacao.
	Metas []Meta `json:"metas,omitempty"`
	Meses int    `json:"meses"`
	// Fixo é uma parcela fixa somada à PLR (também proporcional aos meses).
	Fixo float64 `json:"fixo"`
	// Bruto, quando maior que zero, substitui a fórmula acima.
	Bruto float64 `json:"bruto"`
	// JaRecebido é a PLR já paga pela mesma empresa no mesmo ano-calendário
	// (ex.: antecipação). O imposto incide sobre o total do ano.
	JaRecebido float64 `json:"jaRecebido"`
	// IRRetido é o imposto já retido sobre JaRecebido.
	IRRetido float64 `json:"irRetido"`
	// Pensao é a pensão alimentícia incidente sobre a PLR, dedutível da base
	// (Lei 10.101/2000, art. 3º, § 10).
	Pensao float64 `json:"pensao"`
	// Tabela é o ID ou apelido da vigência. Vazio = tabela em vigor.
	Tabela string `json:"tabela"`

	// Aumentos são as mudanças de salário dentro do ano.
	Aumentos []Aumento `json:"aumentos,omitempty"`
	// Criterio diz qual salário o acordo usa quando houve aumento:
	// "proporcional" (padrão: cada mês conta com o salário daquele mês),
	// "final" (salário do último mês trabalhado) ou um mês de referência
	// de "1" a "12" (salário vigente naquele mês).
	Criterio string `json:"criterio,omitempty"`
	// Inicio é o primeiro mês trabalhado no ano (1 a 12). Zero significa
	// "os últimos Meses meses do ano", o caso de quem foi admitido no meio
	// do ano.
	Inicio int `json:"inicio,omitempty"`
}

// Aumento é uma mudança de salário que vale a partir de um mês do ano.
// Informe o novo salário ou o percentual de reajuste, não os dois.
type Aumento struct {
	Mes        int     `json:"mes"`
	Salario    float64 `json:"salario,omitempty"`
	Percentual float64 `json:"percentual,omitempty"`
}

// Meta é uma meta do acordo de PLR. Informe Pontos (quantos pontos
// percentuais ela soma à participação) ou Peso e Atingimento, em percentual,
// caso em que os pontos são peso × atingimento ÷ 100.
type Meta struct {
	Nome        string  `json:"nome,omitempty"`
	Pontos      float64 `json:"pontos"`
	Peso        float64 `json:"peso,omitempty"`
	Atingimento float64 `json:"atingimento,omitempty"`
}

// pontos devolve quantos pontos percentuais a meta soma à participação.
func (m Meta) pontos() float64 {
	if m.Peso > 0 {
		return m.Peso * m.Atingimento / 100
	}
	return m.Pontos
}

// Trecho é um período contínuo de meses trabalhados com o mesmo salário.
type Trecho struct {
	De      int     `json:"de"`
	Ate     int     `json:"ate"`
	Meses   int     `json:"meses"`
	Salario float64 `json:"salario"`
	// Bruto é quanto este trecho rende de PLR no critério proporcional
	// (sem a parcela fixa).
	Bruto float64 `json:"bruto"`
}

// Alternativa mostra o resultado que outro critério de salário daria.
type Alternativa struct {
	Criterio  string  `json:"criterio"`
	Descricao string  `json:"descricao"`
	Salario   float64 `json:"salario,omitempty"`
	Bruto     float64 `json:"bruto"`
	Imposto   float64 `json:"imposto"`
	Liquido   float64 `json:"liquido"`
	Escolhida bool    `json:"escolhida"`
}

// ParcelaFaixa detalha quanto da base caiu em cada faixa da tabela.
type ParcelaFaixa struct {
	De       float64 `json:"de"`
	Ate      float64 `json:"ate"` // 0 = sem limite
	Aliquota float64 `json:"aliquota"`
	Base     float64 `json:"base"`
	Imposto  float64 `json:"imposto"`
}

// ProximaFaixa informa a distância até a próxima mudança de alíquota.
type ProximaFaixa struct {
	Falta    float64 `json:"falta"`
	Aliquota float64 `json:"aliquota"`
}

// Resultado é a saída completa de um cálculo.
type Resultado struct {
	Entrada Entrada `json:"entrada"`
	Tabela  Tabela  `json:"tabela"`

	// ParticipacaoPct é a participação normalizada em percentual.
	ParticipacaoPct float64 `json:"participacaoPct"`
	// Metas repete as metas informadas com os pontos de cada uma calculados.
	Metas []Meta `json:"metas,omitempty"`
	// Formula é a memória de cálculo da PLR bruta em palavras, de acordo
	// com as opções usadas.
	Formula string `json:"formula"`
	// Bruto é a PLR bruta desta parcela.
	Bruto float64 `json:"bruto"`
	// BaseCalculo = Bruto + JaRecebido − Pensao.
	BaseCalculo float64 `json:"baseCalculo"`
	// Faixa é a posição (1 = isenta) na tabela.
	Faixa    int     `json:"faixa"`
	Aliquota float64 `json:"aliquota"`
	Deducao  float64 `json:"deducao"`
	// ImpostoAno é o imposto total sobre a base acumulada do ano.
	ImpostoAno float64 `json:"impostoAno"`
	// Imposto é o que será retido nesta parcela (ImpostoAno − IRRetido).
	Imposto float64 `json:"imposto"`
	// Liquido = Bruto − Imposto.
	Liquido float64 `json:"liquido"`
	// LiquidoAposPensao = Liquido − Pensao.
	LiquidoAposPensao float64 `json:"liquidoAposPensao"`
	// AliquotaEfetiva = Imposto / Bruto, em percentual.
	AliquotaEfetiva float64        `json:"aliquotaEfetiva"`
	Composicao      []ParcelaFaixa `json:"composicao"`
	Proxima         *ProximaFaixa  `json:"proxima,omitempty"`

	// Os campos abaixo só são preenchidos no cálculo por fórmula.

	// Inicio e Fim delimitam os meses trabalhados (1 = janeiro).
	Inicio int `json:"inicio,omitempty"`
	Fim    int `json:"fim,omitempty"`
	// Criterio é o critério de salário aplicado, já normalizado.
	Criterio string `json:"criterio,omitempty"`
	// SalarioReferencia é o salário usado nos critérios "final" e de mês de
	// referência.
	SalarioReferencia float64 `json:"salarioReferencia,omitempty"`
	// Trechos é o histórico de salário dentro dos meses trabalhados.
	Trechos []Trecho `json:"trechos,omitempty"`
	// Alternativas compara os critérios quando houve aumento.
	Alternativas []Alternativa `json:"alternativas,omitempty"`
}

// Erros de validação.
var (
	ErrSalario       = errors.New("salário deve ser maior que zero")
	ErrMultiplicador = errors.New("multiplicador deve ser maior que zero")
	ErrParticipacao  = errors.New("participação deve ser maior que zero")
	ErrMeses         = errors.New("meses trabalhados deve estar entre 1 e 12")
	ErrNegativo      = errors.New("valores não podem ser negativos")
	ErrPensao        = errors.New("pensão não pode ser maior que a PLR bruta")
	ErrNaoFinito     = errors.New("valor numérico inválido")
	ErrPeriodo       = errors.New("o período trabalhado não cabe no ano: confira o mês inicial e a quantidade de meses")
	ErrAumentoBruto  = errors.New("aumento de salário só se aplica ao cálculo por fórmula, não à PLR bruta informada")
	ErrMetasBruto    = errors.New("metas só se aplicam ao cálculo por fórmula, não à PLR bruta informada")
	ErrMetasETotal   = errors.New("informe a participação total ou as metas separadas, não as duas")
	ErrMetaDupla     = errors.New("meta inválida: informe os pontos ou o peso com o atingimento, não os dois")
)

// Critérios de salário.
const (
	CriterioProporcional = "proporcional"
	CriterioFinal        = "final"
)

func arredondar(v float64) float64 {
	return math.Round(v*100) / 100
}

func (e Entrada) validar() error {
	for _, v := range []float64{e.Salario, e.Multiplicador, e.Participacao, e.Fixo, e.Bruto, e.JaRecebido, e.IRRetido, e.Pensao} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return ErrNaoFinito
		}
		if v < 0 {
			return ErrNegativo
		}
	}
	for _, m := range e.Metas {
		for _, v := range []float64{m.Pontos, m.Peso, m.Atingimento} {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return ErrNaoFinito
			}
			if v < 0 {
				return ErrNegativo
			}
		}
		if m.Peso > 0 && m.Pontos > 0 {
			return ErrMetaDupla
		}
	}
	if e.Bruto > 0 {
		switch {
		case len(e.Aumentos) > 0:
			return ErrAumentoBruto
		case len(e.Metas) > 0:
			return ErrMetasBruto
		}
		return nil
	}
	switch {
	case e.Salario <= 0:
		return ErrSalario
	case e.Multiplicador <= 0:
		return ErrMultiplicador
	case len(e.Metas) > 0 && e.Participacao > 0:
		return ErrMetasETotal
	case e.participacaoPct() <= 0:
		return ErrParticipacao
	case e.Meses < 1 || e.Meses > 12:
		return ErrMeses
	}
	return nil
}

// NormalizarParticipacao converte a participação informada em percentual:
// valores até 1 são frações (0.83 → 83), os demais já são percentuais.
func NormalizarParticipacao(p float64) float64 {
	if p <= 1 {
		return p * 100
	}
	return p
}

// participacaoPct devolve a participação final em percentual: a soma dos
// pontos das metas, quando informadas, ou a participação total.
func (e Entrada) participacaoPct() float64 {
	if len(e.Metas) == 0 {
		return NormalizarParticipacao(e.Participacao)
	}
	soma := 0.0
	for _, m := range e.Metas {
		soma += m.pontos()
	}
	return math.Round(soma*1e6) / 1e6
}

// descreverFormula monta a memória de cálculo em palavras, conforme as
// opções usadas: aumento e critério de salário, metas e parcela fixa.
func descreverFormula(e Entrada, criterio string) string {
	if e.Bruto > 0 {
		return "PLR bruta informada; líquido = bruto − imposto de renda"
	}
	participacao := "participação"
	if len(e.Metas) > 0 {
		participacao = "soma das metas"
		for _, m := range e.Metas {
			if m.Peso > 0 {
				participacao = "soma das metas (peso × atingimento)"
				break
			}
		}
	}
	var texto string
	switch {
	case len(e.Aumentos) == 0:
		texto = "PLR = salário × multiplicador × " + participacao + " × meses ÷ 12"
	case criterio == CriterioProporcional:
		texto = "PLR = soma de cada mês (salário do mês ÷ 12) × multiplicador × " + participacao
	case criterio == CriterioFinal:
		texto = "PLR = salário final × multiplicador × " + participacao + " × meses ÷ 12"
	default:
		mes, _ := strconv.Atoi(criterio)
		texto = "PLR = salário de " + NomeMes(mes) + " × multiplicador × " + participacao + " × meses ÷ 12"
	}
	if e.Fixo > 0 {
		texto += " + parcela fixa × meses ÷ 12"
	}
	return texto
}

// Bruta calcula somente a PLR bruta da entrada.
func Bruta(e Entrada) (float64, error) {
	f, err := formular(e)
	return f.bruto, err
}

// formula é o resultado da parte "salário → PLR bruta" do cálculo.
type formula struct {
	bruto             float64
	inicio, fim       int
	criterio          string
	salarioReferencia float64
	trechos           []Trecho
}

// NormalizarCriterio valida o critério de salário e devolve sua forma
// canônica: "proporcional", "final" ou o número do mês de referência.
func NormalizarCriterio(c string) (string, error) {
	switch c {
	case "", CriterioProporcional, "proporcional-aos-meses", "media", "média":
		return CriterioProporcional, nil
	case CriterioFinal, "ultimo", "último", "atual":
		return CriterioFinal, nil
	}
	if m, err := InterpretarMes(c); err == nil {
		return strconv.Itoa(m), nil
	}
	return "", fmt.Errorf("critério %q desconhecido (use: proporcional, final ou um mês de referência de 1 a 12)", c)
}

// salarios devolve o salário vigente em cada mês do ano (índice 1 a 12).
func (e Entrada) salarios() ([13]float64, error) {
	var porMes [13]float64
	aumentos := append([]Aumento(nil), e.Aumentos...)
	sort.SliceStable(aumentos, func(i, j int) bool { return aumentos[i].Mes < aumentos[j].Mes })
	for i, a := range aumentos {
		switch {
		case a.Mes < 1 || a.Mes > 12:
			return porMes, fmt.Errorf("aumento com mês %d inválido: use de 1 a 12", a.Mes)
		case i > 0 && aumentos[i-1].Mes == a.Mes:
			return porMes, fmt.Errorf("há mais de um aumento em %s", NomeMes(a.Mes))
		case math.IsNaN(a.Salario) || math.IsInf(a.Salario, 0) || math.IsNaN(a.Percentual) || math.IsInf(a.Percentual, 0):
			return porMes, ErrNaoFinito
		case a.Salario < 0 || a.Percentual <= -100:
			return porMes, ErrNegativo
		case (a.Salario > 0) == (a.Percentual != 0):
			return porMes, fmt.Errorf("aumento de %s: informe o novo salário ou o percentual de reajuste", NomeMes(a.Mes))
		}
	}
	atual, proximo := e.Salario, 0
	for mes := 1; mes <= 12; mes++ {
		for proximo < len(aumentos) && aumentos[proximo].Mes == mes {
			if a := aumentos[proximo]; a.Salario > 0 {
				atual = a.Salario
			} else {
				atual = arredondar(atual * (1 + a.Percentual/100))
			}
			proximo++
		}
		porMes[mes] = atual
	}
	return porMes, nil
}

func formular(e Entrada) (formula, error) {
	if err := e.validar(); err != nil {
		return formula{}, err
	}
	if e.Bruto > 0 {
		return formula{bruto: arredondar(e.Bruto)}, nil
	}
	criterio, err := NormalizarCriterio(e.Criterio)
	if err != nil {
		return formula{}, err
	}
	inicio := e.Inicio
	if inicio == 0 {
		inicio = 13 - e.Meses
	}
	fim := inicio + e.Meses - 1
	if inicio < 1 || fim > 12 {
		return formula{}, ErrPeriodo
	}
	porMes, err := e.salarios()
	if err != nil {
		return formula{}, err
	}

	fator := e.Multiplicador * e.participacaoPct() / 100
	f := formula{inicio: inicio, fim: fim, criterio: criterio}
	proporcional := 0.0
	for mes := inicio; mes <= fim; mes++ {
		parcela := porMes[mes] * fator / 12
		proporcional += parcela
		if n := len(f.trechos); n > 0 && f.trechos[n-1].Salario == porMes[mes] {
			f.trechos[n-1].Ate, f.trechos[n-1].Meses = mes, f.trechos[n-1].Meses+1
			f.trechos[n-1].Bruto += parcela
			continue
		}
		f.trechos = append(f.trechos, Trecho{De: mes, Ate: mes, Meses: 1, Salario: porMes[mes], Bruto: parcela})
	}
	for i := range f.trechos {
		f.trechos[i].Bruto = arredondar(f.trechos[i].Bruto)
	}

	fixo := e.Fixo * float64(e.Meses) / 12
	switch criterio {
	case CriterioProporcional:
		f.bruto = arredondar(proporcional + fixo)
	case CriterioFinal:
		f.salarioReferencia = porMes[fim]
	default:
		mes, _ := strconv.Atoi(criterio)
		f.salarioReferencia = porMes[mes]
	}
	if criterio != CriterioProporcional {
		f.bruto = arredondar(f.salarioReferencia*fator*float64(e.Meses)/12 + fixo)
	}
	return f, nil
}

// Calcular executa o cálculo completo: PLR bruta, imposto de renda retido na
// fonte pela tabela exclusiva e valor líquido.
func Calcular(e Entrada) (Resultado, error) {
	r, err := calcular(e)
	if err != nil || len(e.Aumentos) == 0 {
		return r, err
	}
	// Houve aumento: mostra lado a lado o que cada critério daria.
	criterios := []string{CriterioProporcional, CriterioFinal}
	if r.Criterio != CriterioProporcional && r.Criterio != CriterioFinal {
		criterios = append(criterios, r.Criterio)
	}
	for _, c := range criterios {
		outra := e
		outra.Criterio = c
		alt, err := calcular(outra)
		if err != nil {
			return Resultado{}, err
		}
		r.Alternativas = append(r.Alternativas, Alternativa{
			Criterio:  c,
			Descricao: DescreverCriterio(c),
			Salario:   alt.SalarioReferencia,
			Bruto:     alt.Bruto,
			Imposto:   alt.Imposto,
			Liquido:   alt.Liquido,
			Escolhida: c == r.Criterio,
		})
	}
	return r, nil
}

// DescreverCriterio devolve o nome por extenso de um critério normalizado.
func DescreverCriterio(c string) string {
	switch c {
	case CriterioProporcional:
		return "Proporcional aos meses de cada salário"
	case CriterioFinal:
		return "Salário do último mês trabalhado"
	}
	if mes, err := strconv.Atoi(c); err == nil {
		return "Salário vigente em " + NomeMes(mes)
	}
	return c
}

func calcular(e Entrada) (Resultado, error) {
	tabela, err := BuscarTabela(e.Tabela)
	if err != nil {
		return Resultado{}, err
	}
	f, err := formular(e)
	if err != nil {
		return Resultado{}, err
	}
	bruto := f.bruto
	if e.Pensao > bruto {
		return Resultado{}, ErrPensao
	}

	base := arredondar(bruto + e.JaRecebido - e.Pensao)
	if base < 0 {
		base = 0
	}
	idx := tabela.faixaDe(base)
	faixa := tabela.Faixas[idx]

	impostoAno := arredondar(base*faixa.Aliquota/100 - faixa.Deducao)
	if impostoAno < 0 {
		impostoAno = 0
	}
	imposto := arredondar(impostoAno - e.IRRetido)
	if imposto < 0 {
		imposto = 0
	}
	if imposto > bruto {
		imposto = bruto
	}

	r := Resultado{
		Entrada:           e,
		Tabela:            tabela,
		Bruto:             bruto,
		BaseCalculo:       base,
		Faixa:             idx + 1,
		Aliquota:          faixa.Aliquota,
		Deducao:           faixa.Deducao,
		ImpostoAno:        impostoAno,
		Imposto:           imposto,
		Liquido:           arredondar(bruto - imposto),
		LiquidoAposPensao: arredondar(bruto - imposto - e.Pensao),
		Composicao:        compor(tabela, base),
		Inicio:            f.inicio,
		Fim:               f.fim,
		Criterio:          f.criterio,
		SalarioReferencia: f.salarioReferencia,
		Trechos:           f.trechos,
	}
	r.Formula = descreverFormula(e, f.criterio)
	if e.Bruto <= 0 {
		r.ParticipacaoPct = e.participacaoPct()
		for _, m := range e.Metas {
			m.Pontos = math.Round(m.pontos()*1e6) / 1e6
			r.Metas = append(r.Metas, m)
		}
	}
	if bruto > 0 {
		r.AliquotaEfetiva = arredondar(imposto / bruto * 100)
	}
	if faixa.Ate > 0 {
		r.Proxima = &ProximaFaixa{
			Falta:    arredondar(faixa.Ate - base + 0.01),
			Aliquota: tabela.Faixas[idx+1].Aliquota,
		}
	}
	return r, nil
}

// compor distribui a base pelas faixas da tabela (visão marginal). A soma dos
// impostos por faixa equivale a base × alíquota − parcela a deduzir, a menos
// de centavos de arredondamento da própria tabela oficial.
func compor(t Tabela, base float64) []ParcelaFaixa {
	partes := make([]ParcelaFaixa, 0, len(t.Faixas))
	piso := 0.0
	for _, f := range t.Faixas {
		teto := f.Ate
		if teto == 0 || base < teto {
			teto = base
		}
		fatia := teto - piso
		if fatia < 0 {
			fatia = 0
		}
		partes = append(partes, ParcelaFaixa{
			De:       piso,
			Ate:      f.Ate,
			Aliquota: f.Aliquota,
			Base:     arredondar(fatia),
			Imposto:  arredondar(fatia * f.Aliquota / 100),
		})
		if f.Ate == 0 {
			break
		}
		piso = f.Ate
	}
	return partes
}
