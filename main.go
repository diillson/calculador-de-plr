// Calculador de PLR: calcula a PLR bruta, o imposto de renda retido na fonte
// e o valor líquido, pela tabela exclusiva da PLR.
package main

import (
	"os"
	"runtime/debug"

	"github.com/diillson/calculador-de-plr/internal/cli"
)

// version é preenchida no build de release com -ldflags "-X main.version=...".
var version = ""

func versao() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}

func ehTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func main() {
	_, semCor := os.LookupEnv("NO_COLOR")
	os.Exit(cli.Executar(cli.Ambiente{
		Entrada:    os.Stdin,
		Saida:      os.Stdout,
		Erro:       os.Stderr,
		Cor:        ehTerminal(os.Stdout) && !semCor && os.Getenv("TERM") != "dumb",
		Interativo: true,
		Versao:     versao(),
	}, os.Args[1:]))
}
