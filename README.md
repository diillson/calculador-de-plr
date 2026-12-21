# Calculador de PLR

[![CI](https://github.com/diillson/calculador-de-plr/actions/workflows/ci.yaml/badge.svg)](https://github.com/diillson/calculador-de-plr/actions/workflows/ci.yaml)
[![Release](https://img.shields.io/github/v/release/diillson/calculador-de-plr)](https://github.com/diillson/calculador-de-plr/releases/latest)
[![Licença MIT](https://img.shields.io/badge/licen%C3%A7a-MIT-blue)](LICENSE)

Calcula a **PLR bruta**, o **imposto de renda retido na fonte** e o **valor líquido** da sua Participação nos Lucros ou Resultados, pela tabela exclusiva da PLR em vigor.

Dá para usar de dois jeitos, e os dois rodam exatamente o mesmo código:

- **No navegador:** <https://diillson.github.io/calculador-de-plr/> — calculadora com a conta explicada passo a passo, simulações e um terminal embutido. Nada do que você digita sai do seu navegador.
- **No terminal:** um binário único, sem instalação, para macOS, Linux e Windows.

## Instalação

### Binário pronto

Baixe o pacote do seu sistema na [última release](https://github.com/diillson/calculador-de-plr/releases/latest):

| Sistema | Arquivo |
|---|---|
| macOS (Apple Silicon) | `calculador-de-plr_darwin_arm64.tar.gz` |
| macOS (Intel) | `calculador-de-plr_darwin_amd64.tar.gz` |
| Linux x86-64 | `calculador-de-plr_linux_amd64.tar.gz` |
| Linux ARM64 | `calculador-de-plr_linux_arm64.tar.gz` |
| Windows x86-64 | `calculador-de-plr_windows_amd64.zip` |
| Windows ARM64 | `calculador-de-plr_windows_arm64.zip` |

macOS e Linux, em uma linha:

```sh
curl -fsSL "https://github.com/diillson/calculador-de-plr/releases/latest/download/calculador-de-plr_$(uname -s | tr A-Z a-z)_$(uname -m | sed 's/x86_64/amd64/;s/aarch64/arm64/').tar.gz" | tar -xz
./calculador-de-plr --version
```

Windows (PowerShell):

```powershell
iwr https://github.com/diillson/calculador-de-plr/releases/latest/download/calculador-de-plr_windows_amd64.zip -OutFile plr.zip
Expand-Archive plr.zip -DestinationPath . -Force
.\calculador-de-plr.exe --version
```

Cada release traz um `checksums.txt` (SHA-256) e atestado de procedência do build
(`gh attestation verify <arquivo> --repo diillson/calculador-de-plr`).

> No macOS, se o sistema bloquear o binário baixado pelo navegador, rode
> `xattr -d com.apple.quarantine ./calculador-de-plr`.

### Com Go

```sh
go install github.com/diillson/calculador-de-plr@latest
```

## Uso

### Modo perguntas

Rode sem nenhuma flag e responda:

```text
$ calculador-de-plr

 ▍ CALCULADOR DE PLR
   Responda as perguntas. Valores como 7000 ou 7.000,50.

   › Salário base: 7000
   › Multiplicador da PLR (quantidade de salários): 2
   › Participação/atingimento total em % (Enter = informar meta por meta): 83
   › Meses trabalhados (1 a 12): 12
   › Teve aumento no ano? MÊS:NOVO_SALÁRIO, ex.: 7:8500 ou jul:10% (Enter = não):
   › PLR já recebida neste ano (Enter = nenhuma):
   › Pensão alimentícia sobre a PLR (Enter = nenhuma):
   › Tabela: 1) atual, maio/2025+  2) fev/2024 a abr/2025  3) mai/2023 a jan/2024 (Enter = 1):
```

### Com flags

```text
$ calculador-de-plr -s 7000 -m 2 -p 83 -t 12

 ▍ CALCULADOR DE PLR
   Tabela IR-PLR: A partir de maio/2025 · MP 1.294/2025, convertida na Lei 15.191/2025

   Salário ....................... R$ 7.000,00
   Multiplicador ................. 2×
   Participação .................. 83%
   Meses trabalhados ............. 12/12
   ────────────────────────────────────────────────
   PLR bruta ..................... R$ 11.620,00
   Faixa ......................... 3ª · 15%
   Parcela a deduzir ............. R$ 1.360,25
   Imposto de renda retido ....... R$ 382,75
   Alíquota efetiva .............. 3,29%
   ────────────────────────────────────────────────
   PLR LÍQUIDA ................... R$ 11.237,25

   Memória de cálculo: PLR = salário × multiplicador × participação × meses ÷ 12
   Faltam R$ 1.547,01 na base para a faixa de 22,5%.
```

| Flag | O que é |
|---|---|
| `-s`, `--salario` | Salário base |
| `-m`, `--multiplicador` | Multiplicador da PLR (quantidade de salários) |
| `-p`, `--participacao` | Participação/atingimento total em % (`83` ou `0,83`) |
| `--meta` | Meta separada, no lugar de `-p`: `NOME:PONTOS` ou `NOME:PESOxATINGIMENTO` (`lucro:40`, `vendas:50x90`); pode repetir |
| `-t`, `--meses` | Meses trabalhados no período, de 1 a 12 (padrão: 12) |
| `--aumento` | Aumento de salário no ano: `MÊS:NOVO_SALÁRIO` ou `MÊS:%` (`jul:8500`, `7:10%`); pode repetir |
| `--criterio` | Salário usado quando houve aumento: `proporcional` (padrão), `final` ou um mês de referência (`set`, `9`) |
| `--inicio` | Primeiro mês trabalhado (padrão: os últimos `-t` meses do ano) |
| `--fixo` | Parcela fixa somada à PLR (proporcional aos meses) |
| `--bruto` | PLR bruta já conhecida; dispensa `-s`, `-m`, `-p` e `-t` |
| `--ja-recebido` | PLR já recebida da mesma empresa no ano (antecipação) |
| `--ir-retido` | Imposto já retido sobre a PLR já recebida |
| `--pensao` | Pensão alimentícia sobre a PLR (dedutível da base) |
| `--tabela` | Vigência da tabela: `atual`, `2025-05`, `2024-02` ou `2023-05` |
| `--json` | Imprime o resultado completo em JSON |
| `--cor` | Cores na saída: `auto`, `sempre` ou `nunca` (respeita `NO_COLOR`) |

Mais exemplos:

```sh
# Segunda parcela, somando a antecipação que já foi paga no ano
calculador-de-plr --bruto 12000 --ja-recebido 8000 --ir-retido 0

# Valores no formato brasileiro, com pensão, saída em JSON para scripts
calculador-de-plr -s 7.000,50 -m 2,2 -p 90 -t 10 --pensao 1500 --json

# Tabelas de IR da PLR (todas, ou uma vigência)
calculador-de-plr tabela
calculador-de-plr tabela 2024-02 --json
```

### A empresa divulga as metas separadas?

Em vez do total em `-p`, informe cada meta com `--meta`. A participação final é a soma delas:

```text
$ calculador-de-plr -s 7000 -m 2 --meta lucro:40 --meta vendas:25,5 --meta qualidade:20x90

   Participação .................. 83,5% · soma de 3 metas
     lucro ....................... 40%
     vendas ...................... 25,5%
     qualidade ................... 18%  ←  peso 20% × 90% atingido
   ...
   PLR bruta ..................... R$ 11.690,00
   ...
   PLR LÍQUIDA ................... R$ 11.296,75

   Memória de cálculo: PLR = salário × multiplicador × soma das metas (peso × atingimento) × meses ÷ 12
```

Cada meta aceita dois formatos, e o nome é opcional:

| Formato | Significado |
|---|---|
| `lucro:40` | A meta somou 40 pontos percentuais à participação |
| `vendas:50x90` | A meta tem peso de 50% e foi atingida em 90%: soma 45 pontos |

Várias metas também cabem em uma flag só, separadas por ponto e vírgula: `--meta "lucro:40; vendas:25,5"`. Use `-p` ou `--meta`, não os dois.

A linha **Memória de cálculo** no fim do resultado descreve a conta de acordo com o que você informou: metas, aumento de salário, critério e parcela fixa.

### Teve aumento de salário no meio do ano?

Informe o salário do começo do ano em `-s` e o aumento em `--aumento`:

```text
$ calculador-de-plr -s 7000 -m 2 -p 83 --aumento jul:8500

   Critério do salário ........... Proporcional aos meses de cada salário
     jan a jun (6 meses) ......... R$ 7.000,00  →  R$ 5.810,00
     jul a dez (6 meses) ......... R$ 8.500,00  →  R$ 7.055,00
   ────────────────────────────────────────────────
   PLR bruta ..................... R$ 12.865,00
   ...
   PLR LÍQUIDA ................... R$ 12.295,50

   Como ficaria em cada critério (confira qual o seu acordo usa):
   ● Proporcional aos meses de cada salário   R$ 12.295,50 líquidos  ·  R$ 12.865,00 brutos
     Salário do último mês trabalhado         R$ 13.283,03 líquidos  ·  R$ 14.110,00 brutos
```

Cada acordo define qual salário vale, então o programa mostra os critérios lado a lado e você escolhe com `--criterio`:

| Critério | O que considera |
|---|---|
| `proporcional` (padrão) | Cada mês trabalhado conta com o salário daquele mês |
| `final` | O salário do último mês trabalhado vale para o período todo |
| mês de referência (`set`, `9`…) | O salário que estava em vigor naquele mês |

O aumento pode ser o novo salário (`jul:8500`) ou um percentual sobre o salário vigente (`jul:10%`). Para mais de um aumento, repita a flag ou separe com ponto e vírgula: `--aumento "abr:8000; out:10%"`.

**Como os números são lidos.** `7000`, `7.000`, `7.000,50` e `7000.50` são aceitos. Havendo vírgula, ela é o separador decimal. Um ponto seguido de exatamente três dígitos é lido como milhar (`7.000` = sete mil); qualquer outro ponto é decimal (`1.5`). Na participação total, valores até `1` são frações (`0,83` = 83%); em `--meta` o valor é sempre em pontos percentuais.

> A flag antiga `--periodo` (`maio-mais`, `jan-abr`) continua funcionando como apelido de `--tabela`.

## Como o cálculo é feito

```text
PLR bruta       = (salário × multiplicador × participação + parcela fixa) × meses ÷ 12
                  com aumento no ano, no critério proporcional:
                  soma, mês a mês, de salário do mês × multiplicador × participação ÷ 12
                  com metas separadas:
                  participação = soma dos pontos de cada meta (ou peso × atingimento ÷ 100)
base de cálculo = PLR bruta + PLR já recebida no ano − pensão alimentícia
imposto do ano  = base × alíquota − parcela a deduzir      (nunca menor que zero)
imposto retido  = imposto do ano − imposto já retido no ano
PLR líquida     = PLR bruta − imposto retido
```

A PLR é tributada **exclusivamente na fonte**, separada dos demais rendimentos, por uma tabela anual própria (Lei 10.101/2000, art. 3º, §§ 5º a 11). O imposto incide sobre o total de PLR pago pela mesma empresa no ano-calendário, por isso a antecipação entra na base da segunda parcela.

### Tabela em vigor: PLR paga a partir de maio/2025

| PLR no ano | Alíquota | Parcela a deduzir |
|---|---|---|
| Até R$ 8.214,40 | isento | R$ 0,00 |
| R$ 8.214,41 a R$ 9.922,28 | 7,5% | R$ 616,08 |
| R$ 9.922,29 a R$ 13.167,00 | 15% | R$ 1.360,25 |
| R$ 13.167,01 a R$ 16.380,38 | 22,5% | R$ 2.347,78 |
| Acima de R$ 16.380,38 | 27,5% | R$ 3.166,80 |

Base legal: MP 1.294/2025, convertida na Lei 15.191/2025. Esta continua sendo a tabela aplicada em 2026: a Lei 15.270/2025 (isenção para quem ganha até R$ 5.000 por mês) alterou as tabelas mensal e anual dos rendimentos comuns, não a tabela exclusiva da PLR.

As vigências anteriores também estão disponíveis em `--tabela`:

| ID | Vigência | Isenção até | Base legal |
|---|---|---|---|
| `2025-05` (atual) | 01/05/2025 em diante | R$ 8.214,40 | Lei 15.191/2025 |
| `2024-02` | 01/02/2024 a 30/04/2025 | R$ 7.640,80 | Lei 14.848/2024 |
| `2023-05` | 01/05/2023 a 31/01/2024 | R$ 7.407,11 | Lei 14.663/2023 |

> Este programa é uma simulação. As regras de PLR (multiplicador, parcela fixa, tetos, proporcionalidade) variam conforme o acordo ou a convenção coletiva de cada categoria. Confira sempre com o seu holerite.

## Desenvolvimento

Requisitos: Go 1.27 ou mais novo e `make`.

```sh
git clone https://github.com/diillson/calculador-de-plr.git
cd calculador-de-plr

make build      # compila a CLI para esta máquina
make testar     # go vet + testes com detector de corrida
make lint       # gofmt + golangci-lint
make servir     # compila o WebAssembly e serve a interface web em http://localhost:8080
make dist       # pacotes de release de todas as plataformas em dist/
```

### Estrutura

```text
main.go              entrada da CLI
internal/plr/        núcleo: tabelas, cálculo e formatação (só biblioteca padrão)
internal/cli/        linha de comando (Cobra), modo perguntas e saída
cmd/wasm/            ponte que expõe o núcleo e a CLI ao navegador
web/                 interface web (HTML, CSS e JavaScript puros)
```

A interface web não reimplementa nenhuma regra: o formulário monta os mesmos argumentos da linha de comando e chama a CLI compilada para WebAssembly. Para atualizar uma tabela, basta editar `internal/plr/tabelas.go`; os testes conferem se as parcelas a deduzir são coerentes com as faixas.

### Automação

| Workflow | Quando roda | O que faz |
|---|---|---|
| `ci.yaml` | push em `develop` e pull requests | testes, lint, binários de todas as plataformas e site; em `develop`, abre o PR para `main` |
| `release.yaml` | push em `main` | mantém o PR de release (Release Please) e, quando ele é mergeado, anexa os binários, o `checksums.txt` e o atestado de procedência |
| `pages.yaml` | push em `main` | compila o WebAssembly e publica a interface web no GitHub Pages |

As mensagens de commit seguem [Conventional Commits](https://www.conventionalcommits.org/pt-br/), que é de onde o Release Please tira a versão e o changelog.

## Contribuindo

Ideias, correções e atualizações de tabela são bem-vindas: veja o [CONTRIBUTING.md](CONTRIBUTING.md).

## Licença

[MIT](LICENSE).
