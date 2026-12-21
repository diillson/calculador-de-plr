package plr

import (
	"fmt"
	"strconv"
	"strings"
)

// Numero formata um valor no padrão brasileiro com as casas decimais pedidas:
// 11620.5 → "11.620,50".
func Numero(v float64, casas int) string {
	s := strconv.FormatFloat(v, 'f', casas, 64)
	sinal := ""
	if strings.HasPrefix(s, "-") {
		sinal, s = "-", s[1:]
	}
	inteiro, decimal, _ := strings.Cut(s, ".")
	var b strings.Builder
	for i, c := range inteiro {
		if i > 0 && (len(inteiro)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	if decimal != "" {
		b.WriteByte(',')
		b.WriteString(decimal)
	}
	return sinal + b.String()
}

// Moeda formata um valor em reais: 11620.5 → "R$ 11.620,50".
func Moeda(v float64) string {
	return "R$ " + Numero(v, 2)
}

// Percentual formata uma alíquota sem zeros sobrando: 7.5 → "7,5%", 15 → "15%".
func Percentual(v float64) string {
	s := strconv.FormatFloat(v, 'f', 2, 64)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	return strings.Replace(s, ".", ",", 1) + "%"
}

// Enxuto formata um número sem zeros decimais sobrando: 2 → "2", 1.5 → "1,5".
func Enxuto(v float64) string {
	s := strconv.FormatFloat(v, 'f', 4, 64)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	inteiro, decimal, tem := strings.Cut(s, ".")
	n, _ := strconv.ParseFloat(inteiro, 64)
	out := Numero(n, 0)
	if tem {
		out += "," + decimal
	}
	return out
}

// InterpretarNumero lê um número digitado por uma pessoa, aceitando tanto o
// formato brasileiro ("7.000,50", "R$ 7.000,50", "83%") quanto o formato com
// ponto decimal ("7000.50").
//
// Regras, na ordem:
//  1. havendo vírgula, ela é o separador decimal e os pontos são de milhar;
//  2. vários pontos são de milhar ("1.234.567");
//  3. um único ponto seguido de exatamente três dígitos é de milhar
//     ("7.000" = sete mil), salvo quando a parte inteira é zero ("0.835");
//  4. qualquer outro ponto é decimal ("7000.50", "1.5").
func InterpretarNumero(texto string) (float64, error) {
	s := strings.TrimSpace(texto)
	s = strings.TrimPrefix(strings.ToUpper(s), "R$")
	s = strings.TrimSuffix(s, "%")
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "\u00a0", "")
	if s == "" {
		return 0, fmt.Errorf("número vazio")
	}
	switch {
	case strings.Contains(s, ","):
		s = strings.ReplaceAll(s, ".", "")
		s = strings.Replace(s, ",", ".", 1)
	case strings.Count(s, ".") > 1 || pontoDeMilhar(s):
		s = strings.ReplaceAll(s, ".", "")
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("%q não é um número válido", strings.TrimSpace(texto))
	}
	return v, nil
}

// pontoDeMilhar reconhece o padrão "7.000": um ponto, três dígitos depois e
// parte inteira de um a três dígitos diferente de zero.
func pontoDeMilhar(s string) bool {
	inteiro, resto, tem := strings.Cut(strings.TrimPrefix(s, "-"), ".")
	if !tem || len(resto) != 3 || len(inteiro) < 1 || len(inteiro) > 3 {
		return false
	}
	for _, c := range inteiro + resto {
		if c < '0' || c > '9' {
			return false
		}
	}
	return strings.Trim(inteiro, "0") != ""
}

var mesesDoAno = [...]string{"", "janeiro", "fevereiro", "março", "abril", "maio", "junho", "julho", "agosto", "setembro", "outubro", "novembro", "dezembro"}

// NomeMes devolve o nome do mês (1 = "janeiro").
func NomeMes(mes int) string {
	if mes < 1 || mes > 12 {
		return fmt.Sprintf("mês %d", mes)
	}
	return mesesDoAno[mes]
}

// AbrevMes devolve a abreviação de três letras do mês (1 = "jan").
func AbrevMes(mes int) string {
	nome := NomeMes(mes)
	if mes < 1 || mes > 12 {
		return nome
	}
	return string([]rune(nome)[:3])
}

// InterpretarMes lê um mês por número ("7"), nome ("julho") ou abreviação
// ("jul").
func InterpretarMes(texto string) (int, error) {
	s := strings.ToLower(strings.TrimSpace(texto))
	if n, err := strconv.Atoi(s); err == nil {
		if n < 1 || n > 12 {
			return 0, fmt.Errorf("mês %d inválido: use de 1 a 12", n)
		}
		return n, nil
	}
	s = strings.ReplaceAll(s, "ç", "c")
	if len(s) >= 3 {
		for mes := 1; mes <= 12; mes++ {
			if nome := strings.ReplaceAll(mesesDoAno[mes], "ç", "c"); strings.HasPrefix(nome, s) {
				return mes, nil
			}
		}
	}
	return 0, fmt.Errorf("%q não é um mês: use de 1 a 12 ou o nome (jan, fev, mar)", strings.TrimSpace(texto))
}

// InterpretarAumento lê um aumento no formato "MÊS:VALOR": "7:8500",
// "jul:8.500,00" (novo salário) ou "jul:10%" (reajuste percentual).
func InterpretarAumento(texto string) (Aumento, error) {
	mes, valor, ok := strings.Cut(texto, ":")
	if !ok {
		return Aumento{}, fmt.Errorf("aumento %q inválido: use MÊS:NOVO_SALÁRIO (7:8500) ou MÊS:PERCENTUAL (jul:10%%)", strings.TrimSpace(texto))
	}
	m, err := InterpretarMes(mes)
	if err != nil {
		return Aumento{}, err
	}
	valor = strings.TrimSpace(valor)
	n, err := InterpretarNumero(strings.TrimPrefix(valor, "+"))
	if err != nil {
		return Aumento{}, err
	}
	if n <= 0 {
		return Aumento{}, fmt.Errorf("aumento de %s: informe um valor maior que zero", NomeMes(m))
	}
	if strings.HasSuffix(valor, "%") {
		return Aumento{Mes: m, Percentual: n}, nil
	}
	return Aumento{Mes: m, Salario: n}, nil
}

// InterpretarAumentos lê vários aumentos separados por ponto e vírgula.
func InterpretarAumentos(texto string) ([]Aumento, error) {
	var lista []Aumento
	for _, parte := range strings.Split(texto, ";") {
		if strings.TrimSpace(parte) == "" {
			continue
		}
		a, err := InterpretarAumento(parte)
		if err != nil {
			return nil, err
		}
		lista = append(lista, a)
	}
	if len(lista) == 0 {
		return nil, fmt.Errorf("nenhum aumento informado")
	}
	return lista, nil
}

// InterpretarMeta lê uma meta no formato "NOME:PONTOS" ("lucro:40" soma 40
// pontos percentuais à participação) ou "NOME:PESOxATINGIMENTO"
// ("vendas:50x90": peso de 50%, atingida em 90%, soma 45 pontos). O nome é
// opcional: "40" e "50x90" também valem.
func InterpretarMeta(texto string) (Meta, error) {
	nome, valor := "", strings.TrimSpace(texto)
	if i := strings.LastIndex(valor, ":"); i >= 0 {
		nome, valor = strings.TrimSpace(valor[:i]), strings.TrimSpace(valor[i+1:])
	}
	invalida := func() (Meta, error) {
		return Meta{}, fmt.Errorf("meta %q inválida: use NOME:PONTOS (lucro:40) ou NOME:PESOxATINGIMENTO (vendas:50x90)", strings.TrimSpace(texto))
	}
	valor = strings.NewReplacer("×", "x", "*", "x", "X", "x").Replace(valor)
	if peso, atingimento, ok := strings.Cut(valor, "x"); ok {
		p, errP := InterpretarNumero(peso)
		a, errA := InterpretarNumero(atingimento)
		if errP != nil || errA != nil || p <= 0 || a < 0 {
			return invalida()
		}
		return Meta{Nome: nome, Peso: p, Atingimento: a}, nil
	}
	pontos, err := InterpretarNumero(valor)
	if err != nil || pontos < 0 {
		return invalida()
	}
	return Meta{Nome: nome, Pontos: pontos}, nil
}

// InterpretarMetas lê várias metas separadas por ponto e vírgula.
func InterpretarMetas(texto string) ([]Meta, error) {
	var lista []Meta
	for _, parte := range strings.Split(texto, ";") {
		if strings.TrimSpace(parte) == "" {
			continue
		}
		m, err := InterpretarMeta(parte)
		if err != nil {
			return nil, err
		}
		lista = append(lista, m)
	}
	if len(lista) == 0 {
		return nil, fmt.Errorf("nenhuma meta informada")
	}
	return lista, nil
}
