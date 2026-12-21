//go:build js && wasm

// O binário WebAssembly expõe ao navegador o mesmo núcleo de cálculo e a
// mesma CLI usados no terminal. Tudo fica em globalThis.plr:
//
//	plr.calcular(jsonEntrada)  → JSON {ok, resultado | erro}
//	plr.executar([args...])    → {saida, codigo}   (a CLI de verdade)
//	plr.tabelas()              → JSON com as tabelas
//	plr.perguntas()            → JSON com o roteiro do modo interativo
//	plr.validar(flag, texto)   → JSON {ok, arg, valor | erro}
//	plr.numero(texto)          → JSON {ok, valor | erro}
//	plr.versao                 → versão do build
package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"syscall/js"

	"github.com/diillson/calculador-de-plr/internal/cli"
	"github.com/diillson/calculador-de-plr/internal/plr"
)

var version = "dev"

func comoJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return `{"ok":false,"erro":"falha ao serializar"}`
	}
	return string(b)
}

func calcular(_ js.Value, args []js.Value) any {
	if len(args) != 1 {
		return comoJSON(map[string]any{"ok": false, "erro": "esperado 1 argumento"})
	}
	var e plr.Entrada
	if err := json.Unmarshal([]byte(args[0].String()), &e); err != nil {
		return comoJSON(map[string]any{"ok": false, "erro": "entrada inválida: " + err.Error()})
	}
	r, err := plr.Calcular(e)
	if err != nil {
		return comoJSON(map[string]any{"ok": false, "erro": err.Error()})
	}
	return comoJSON(map[string]any{"ok": true, "resultado": r})
}

func executar(_ js.Value, args []js.Value) any {
	var argv []string
	if len(args) == 1 {
		for i := 0; i < args[0].Length(); i++ {
			argv = append(argv, args[0].Index(i).String())
		}
	}
	var saida bytes.Buffer
	codigo := cli.Executar(cli.Ambiente{
		Entrada: strings.NewReader(""),
		Saida:   &saida,
		Erro:    &saida,
		Cor:     true,
		Versao:  version,
	}, argv)
	return map[string]any{"saida": saida.String(), "codigo": codigo}
}

func validar(_ js.Value, args []js.Value) any {
	if len(args) != 2 {
		return comoJSON(map[string]any{"ok": false, "erro": "esperados 2 argumentos"})
	}
	arg, valor, err := cli.ValidarResposta(args[0].String(), args[1].String())
	if err != nil {
		return comoJSON(map[string]any{"ok": false, "erro": err.Error()})
	}
	return comoJSON(map[string]any{"ok": true, "arg": arg, "valor": valor})
}

func numero(_ js.Value, args []js.Value) any {
	if len(args) != 1 {
		return comoJSON(map[string]any{"ok": false, "erro": "esperado 1 argumento"})
	}
	v, err := plr.InterpretarNumero(args[0].String())
	if err != nil {
		return comoJSON(map[string]any{"ok": false, "erro": err.Error()})
	}
	return comoJSON(map[string]any{"ok": true, "valor": v})
}

func main() {
	api := js.Global().Get("Object").New()
	api.Set("versao", version)
	api.Set("calcular", js.FuncOf(calcular))
	api.Set("executar", js.FuncOf(executar))
	api.Set("validar", js.FuncOf(validar))
	api.Set("numero", js.FuncOf(numero))
	api.Set("tabelas", js.FuncOf(func(js.Value, []js.Value) any { return comoJSON(plr.Tabelas()) }))
	api.Set("perguntas", js.FuncOf(func(js.Value, []js.Value) any { return comoJSON(cli.Perguntas()) }))
	js.Global().Set("plr", api)

	if pronto := js.Global().Get("plrPronto"); pronto.Type() == js.TypeFunction {
		pronto.Invoke()
	}
	select {}
}
