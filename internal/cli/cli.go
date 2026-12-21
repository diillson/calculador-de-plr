// Package cli implementa a linha de comando do calculador de PLR.
//
// O mesmo pacote roda no terminal (main.go) e dentro do navegador
// (cmd/wasm), por isso nada aqui usa os.Stdin/os.Stdout diretamente nem
// encerra o processo: tudo passa pelo Ambiente.
package cli

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/diillson/calculador-de-plr/internal/plr"
)

// Nome é o nome do executável mostrado na ajuda.
const Nome = "calculador-de-plr"

// Ambiente descreve onde a CLI está rodando.
type Ambiente struct {
	Entrada io.Reader
	Saida   io.Writer
	Erro    io.Writer
	// Cor indica se a saída aceita sequências ANSI.
	Cor bool
	// Interativo indica se há uma pessoa para responder perguntas.
	Interativo bool
	Versao     string
}

// numero é uma flag numérica que aceita o formato brasileiro ("7.000,50").
type numero float64

func (n *numero) String() string { return strconv.FormatFloat(float64(*n), 'f', -1, 64) }
func (n *numero) Type() string   { return "valor" }
func (n *numero) Set(s string) error {
	v, err := plr.InterpretarNumero(s)
	if err != nil {
		return err
	}
	*n = numero(v)
	return nil
}

type opcoes struct {
	salario, multiplicador, participacao   numero
	fixo, bruto, jaRecebido, irRetido, pen numero
	meses, inicio                          int
	tabela, periodo, cor, criterio         string
	aumentos, metas                        []string
	json                                   bool
}

func (o opcoes) entrada() (plr.Entrada, error) {
	tabela := o.tabela
	if tabela == "" {
		tabela = o.periodo
	}
	e := plr.Entrada{
		Salario:       float64(o.salario),
		Multiplicador: float64(o.multiplicador),
		Participacao:  float64(o.participacao),
		Meses:         o.meses,
		Fixo:          float64(o.fixo),
		Bruto:         float64(o.bruto),
		JaRecebido:    float64(o.jaRecebido),
		IRRetido:      float64(o.irRetido),
		Pensao:        float64(o.pen),
		Tabela:        tabela,
		Criterio:      strings.ToLower(strings.TrimSpace(o.criterio)),
		Inicio:        o.inicio,
	}
	for _, texto := range o.metas {
		lista, err := plr.InterpretarMetas(texto)
		if err != nil {
			return e, err
		}
		e.Metas = append(e.Metas, lista...)
	}
	for _, texto := range o.aumentos {
		lista, err := plr.InterpretarAumentos(texto)
		if err != nil {
			return e, err
		}
		e.Aumentos = append(e.Aumentos, lista...)
	}
	return e, nil
}

// Executar roda a CLI com os argumentos dados (sem o nome do programa) e
// devolve o código de saída.
func Executar(amb Ambiente, args []string) int {
	raiz := novoComando(&amb)
	raiz.SetArgs(args)
	if err := raiz.Execute(); err != nil {
		p := novaPaleta(amb.Cor)
		amb.eprintf("%s %v\n", p.erro("erro:"), err)
		if !errors.Is(err, errEntradaEncerrada) {
			amb.eprintf("%s\n", p.fraco("Use \""+Nome+" --help\" para ver as opções."))
		}
		return 1
	}
	return 0
}

var errEntradaEncerrada = errors.New("entrada encerrada antes do fim das perguntas")

func novoComando(amb *Ambiente) *cobra.Command {
	var o opcoes

	raiz := &cobra.Command{
		Use:   Nome,
		Short: "Calcula a PLR bruta, o imposto de renda retido na fonte e o valor líquido",
		Long: `Calcula a PLR (Participação nos Lucros ou Resultados) e o imposto de renda
retido na fonte pela tabela exclusiva da PLR (Lei 10.101/2000).

PLR bruta = salário × multiplicador × participação × meses/12 (+ parcela fixa)

A empresa divulga as metas separadas? Em vez de -p, use --meta para cada uma
(--meta lucro:40 --meta vendas:50x90): a participação final é a soma delas.

Teve aumento no ano? Use --aumento MÊS:NOVO_SALÁRIO. Por padrão cada mês conta
com o salário daquele mês; se o seu acordo usa o salário final ou o de um mês
de referência, informe --criterio.

Sem nenhuma flag, o programa faz as perguntas uma a uma.
Os valores aceitam o formato brasileiro: 7000, 7.000, 7.000,50 ou 7000.50.`,
		Example: `  ` + Nome + ` -s 7000 -m 2 -p 83 -t 12
  ` + Nome + ` -s 7000 -m 2 --meta lucro:40 --meta vendas:25,5 --meta qualidade:20x90
  ` + Nome + ` -s 7000 -m 2 -p 83 --aumento jul:8500
  ` + Nome + ` -s 7000 -m 2 -p 83 --aumento 7:10% --criterio final
  ` + Nome + ` --bruto 25000 --ja-recebido 8000 --ir-retido 0
  ` + Nome + ` -s 7.000,50 -m 2,2 -p 90 -t 10 --pensao 1500 --json
  ` + Nome + ` tabela`,
		Version:       amb.Versao,
		Args:          cobra.NoArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			aplicarCor(amb, o.cor)
			if cmd.Flags().NFlag() == 0 || (cmd.Flags().NFlag() == 1 && cmd.Flags().Changed("cor")) {
				if !amb.Interativo {
					return cmd.Help()
				}
				if err := perguntar(amb, &o); err != nil {
					return err
				}
			}
			entrada, err := o.entrada()
			if err != nil {
				return err
			}
			r, err := plr.Calcular(entrada)
			if err != nil {
				return err
			}
			if o.json {
				enc := json.NewEncoder(amb.Saida)
				enc.SetIndent("", "  ")
				return enc.Encode(r)
			}
			imprimirResultado(amb, r)
			return nil
		},
	}
	raiz.SetIn(amb.Entrada)
	raiz.SetOut(amb.Saida)
	raiz.SetErr(amb.Erro)
	raiz.SetVersionTemplate(Nome + " {{.Version}}\n")
	raiz.SetUsageTemplate(modeloDeUso)
	raiz.SetHelpCommand(&cobra.Command{Hidden: true})
	raiz.PersistentFlags().BoolP("help", "h", false, "mostra esta ajuda")
	if amb.Versao != "" {
		raiz.Flags().BoolP("version", "v", false, "mostra a versão")
	}
	raiz.CompletionOptions.HiddenDefaultCmd = true

	f := raiz.Flags()
	f.SortFlags = false
	f.VarP(&o.salario, "salario", "s", "salário base")
	f.VarP(&o.multiplicador, "multiplicador", "m", "multiplicador da PLR (quantidade de salários)")
	f.VarP(&o.participacao, "participacao", "p", "participação/atingimento total em % (83 ou 0,83)")
	f.StringArrayVar(&o.metas, "meta", nil, "meta separada, no lugar de -p: NOME:PONTOS ou NOME:PESOxATINGIMENTO (lucro:40, vendas:50x90); pode repetir")
	f.IntVarP(&o.meses, "meses", "t", 12, "meses trabalhados no período (1 a 12)")
	f.StringArrayVar(&o.aumentos, "aumento", nil, "aumento no ano, MÊS:NOVO_SALÁRIO ou MÊS:% (7:8500, jul:10%); pode repetir")
	f.StringVar(&o.criterio, "criterio", "", "salário usado quando houve aumento: proporcional, final ou mês de referência (1 a 12)")
	f.IntVar(&o.inicio, "inicio", 0, "primeiro mês trabalhado (padrão: os últimos -t meses do ano)")
	f.Var(&o.fixo, "fixo", "parcela fixa somada à PLR (proporcional aos meses)")
	f.Var(&o.bruto, "bruto", "PLR bruta já conhecida (dispensa -s/-m/-p/-t)")
	f.Var(&o.jaRecebido, "ja-recebido", "PLR já recebida da mesma empresa no ano (antecipação)")
	f.Var(&o.irRetido, "ir-retido", "imposto já retido sobre a PLR já recebida")
	f.Var(&o.pen, "pensao", "pensão alimentícia sobre a PLR (dedutível da base)")
	f.StringVar(&o.tabela, "tabela", "", "vigência da tabela: atual, 2025-05, 2024-02, 2023-05")
	f.StringVar(&o.periodo, "periodo", "", "apelido antigo de --tabela: maio-mais ou jan-abr")
	f.BoolVar(&o.json, "json", false, "imprime o resultado completo em JSON")
	f.StringVar(&o.cor, "cor", "auto", "cores na saída: auto, sempre ou nunca")
	_ = f.MarkDeprecated("periodo", "use --tabela")
	raiz.MarkFlagsMutuallyExclusive("tabela", "periodo")

	raiz.AddCommand(comandoTabela(amb, &o))
	return raiz
}

func aplicarCor(amb *Ambiente, modo string) {
	switch strings.ToLower(modo) {
	case "sempre", "always":
		amb.Cor = true
	case "nunca", "never":
		amb.Cor = false
	}
}

func comandoTabela(amb *Ambiente, o *opcoes) *cobra.Command {
	var comoJSON bool
	cmd := &cobra.Command{
		Use:     "tabela [vigência]",
		Aliases: []string{"tabelas"},
		Short:   "Mostra as tabelas de IR da PLR (todas ou uma vigência)",
		Example: "  " + Nome + " tabela\n  " + Nome + " tabela atual\n  " + Nome + " tabela 2024-02 --json",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			aplicarCor(amb, o.cor)
			tabelas := plr.Tabelas()
			if len(args) == 1 {
				t, err := plr.BuscarTabela(args[0])
				if err != nil {
					return err
				}
				tabelas = []plr.Tabela{t}
			}
			if comoJSON {
				enc := json.NewEncoder(amb.Saida)
				enc.SetIndent("", "  ")
				return enc.Encode(tabelas)
			}
			for _, t := range tabelas {
				imprimirTabela(amb, t)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&comoJSON, "json", false, "imprime em JSON")
	cmd.Flags().StringVar(&o.cor, "cor", "auto", "cores na saída: auto, sempre ou nunca")
	return cmd
}

const modeloDeUso = `Uso:
  {{.UseLine}}{{if .HasAvailableSubCommands}}
  {{.CommandPath}} [comando]{{end}}{{if .HasExample}}

Exemplos:
{{.Example}}{{end}}{{if .HasAvailableSubCommands}}

Comandos:{{range .Commands}}{{if .IsAvailableCommand}}
  {{rpad .Name .NamePadding}} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableLocalFlags}}

Opções:
{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableInheritedFlags}}

Opções globais:
{{.InheritedFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}
`

// Pergunta é um passo do modo interativo. A lista é compartilhada com a
// versão web para que o terminal do navegador faça as mesmas perguntas.
type Pergunta struct {
	Flag     string `json:"flag"`
	Texto    string `json:"texto"`
	Inteiro  bool   `json:"inteiro,omitempty"`
	Opcional bool   `json:"opcional,omitempty"`
	// Depende nomeia outra flag que precisa ter valor maior que zero para
	// esta pergunta ser feita.
	Depende string `json:"depende,omitempty"`
	// Sem nomeia outra flag que, se já tiver valor, dispensa esta pergunta.
	Sem string `json:"sem,omitempty"`
}

// Perguntas devolve o roteiro do modo interativo.
func Perguntas() []Pergunta {
	return []Pergunta{
		{Flag: "salario", Texto: "Salário base"},
		{Flag: "multiplicador", Texto: "Multiplicador da PLR (quantidade de salários)"},
		{Flag: "participacao", Texto: "Participação/atingimento total em % (Enter = informar meta por meta)", Opcional: true},
		{Flag: "meta", Texto: "Metas separadas por ';', NOME:PONTOS ou NOME:PESOxATINGIMENTO, ex.: lucro:40; vendas:50x90", Sem: "participacao"},
		{Flag: "meses", Texto: "Meses trabalhados (1 a 12)", Inteiro: true},
		{Flag: "aumento", Texto: "Teve aumento no ano? MÊS:NOVO_SALÁRIO, ex.: 7:8500 ou jul:10% (Enter = não)", Opcional: true},
		{Flag: "criterio", Texto: "O acordo usa: 1) cada mês com o seu salário  2) o salário final (Enter = 1)", Opcional: true, Depende: "aumento"},
		{Flag: "ja-recebido", Texto: "PLR já recebida neste ano (Enter = nenhuma)", Opcional: true},
		{Flag: "ir-retido", Texto: "IR já retido sobre ela (Enter = 0)", Opcional: true, Depende: "ja-recebido"},
		{Flag: "pensao", Texto: "Pensão alimentícia sobre a PLR (Enter = nenhuma)", Opcional: true},
		{Flag: "tabela", Texto: "Tabela: 1) atual, maio/2025+  2) fev/2024 a abr/2025  3) mai/2023 a jan/2024 (Enter = 1)", Opcional: true},
	}
}

// ResolverEscolhaTabela traduz a resposta da pergunta de tabela ("1", "2",
// "3" ou um ID/apelido) em um ID de tabela.
func ResolverEscolhaTabela(resposta string) (string, error) {
	resposta = strings.TrimSpace(resposta)
	tabelas := plr.Tabelas()
	if n, err := strconv.Atoi(resposta); err == nil && n >= 1 && n <= len(tabelas) {
		return tabelas[n-1].ID, nil
	}
	t, err := plr.BuscarTabela(resposta)
	if err != nil {
		return "", err
	}
	return t.ID, nil
}

func perguntar(amb *Ambiente, o *opcoes) error {
	p := novaPaleta(amb.Cor)
	leitor := bufio.NewReader(amb.Entrada)
	amb.printf("\n %s %s\n %s\n\n", p.marca("▍"), p.titulo("CALCULADOR DE PLR"),
		p.fraco("  Responda as perguntas. Valores como 7000 ou 7.000,50."))

	destinos := o.destinos()
	for _, q := range Perguntas() {
		if (q.Depende != "" && !o.respondida(q.Depende)) || (q.Sem != "" && o.respondida(q.Sem)) {
			continue
		}
		for {
			amb.printf("   %s %s ", p.marca("›"), q.Texto+":")
			linha, err := leitor.ReadString('\n')
			linha = strings.TrimSpace(linha)
			if err != nil && linha == "" {
				amb.printf("\n")
				return errEntradaEncerrada
			}
			if linha == "" && q.Opcional {
				break
			}
			if erro := aplicarResposta(o, destinos, q, linha); erro != nil {
				amb.printf("     %s\n", p.erro(erro.Error()))
				continue
			}
			break
		}
	}
	return nil
}

// respondida diz se a flag recebeu um valor que habilita perguntas dependentes.
func (o *opcoes) respondida(flag string) bool {
	switch flag {
	case "aumento":
		return len(o.aumentos) > 0
	case "meta":
		return len(o.metas) > 0
	}
	d, ok := o.destinos()[flag]
	return ok && *d > 0
}

func (o *opcoes) destinos() map[string]*numero {
	return map[string]*numero{
		"salario": &o.salario, "multiplicador": &o.multiplicador, "participacao": &o.participacao,
		"ja-recebido": &o.jaRecebido, "ir-retido": &o.irRetido, "pensao": &o.pen,
	}
}

// ValidarResposta confere uma resposta do modo interativo com as mesmas regras
// do terminal. Devolve o texto a passar para a flag e o valor numérico lido.
// É o que o terminal da versão web usa para fazer as perguntas.
func ValidarResposta(flag, linha string) (arg string, valor float64, err error) {
	linha = strings.TrimSpace(linha)
	for _, q := range Perguntas() {
		if q.Flag != flag {
			continue
		}
		var o opcoes
		if err := aplicarResposta(&o, o.destinos(), q, linha); err != nil {
			return "", 0, err
		}
		switch {
		case flag == "tabela":
			return o.tabela, 0, nil
		case flag == "aumento", flag == "meta":
			return linha, 1, nil
		case flag == "criterio":
			return o.criterio, 0, nil
		case q.Inteiro:
			return strconv.Itoa(o.meses), float64(o.meses), nil
		}
		return linha, float64(*o.destinos()[flag]), nil
	}
	return "", 0, fmt.Errorf("pergunta desconhecida: %s", flag)
}

func aplicarResposta(o *opcoes, destinos map[string]*numero, q Pergunta, linha string) error {
	switch {
	case q.Flag == "tabela":
		id, err := ResolverEscolhaTabela(linha)
		if err != nil {
			return err
		}
		o.tabela = id
	case q.Flag == "aumento":
		if _, err := plr.InterpretarAumentos(linha); err != nil {
			return err
		}
		o.aumentos = []string{linha}
	case q.Flag == "meta":
		metas, err := plr.InterpretarMetas(linha)
		if err != nil {
			return err
		}
		if _, err := plr.Bruta(plr.Entrada{Salario: 1, Multiplicador: 1, Meses: 12, Metas: metas}); err != nil {
			return err
		}
		o.metas = []string{linha}
	case q.Flag == "criterio":
		escolha := map[string]string{"1": plr.CriterioProporcional, "2": plr.CriterioFinal}[linha]
		if escolha == "" {
			var err error
			if escolha, err = plr.NormalizarCriterio(strings.ToLower(linha)); err != nil {
				return err
			}
		}
		o.criterio = escolha
	case q.Inteiro:
		n, err := strconv.Atoi(linha)
		if err != nil || n < 1 || n > 12 {
			return plr.ErrMeses
		}
		o.meses = n
	default:
		if err := destinos[q.Flag].Set(linha); err != nil {
			return err
		}
		if *destinos[q.Flag] < 0 || (!q.Opcional && *destinos[q.Flag] == 0) {
			return errors.New("informe um valor maior que zero")
		}
	}
	return nil
}
