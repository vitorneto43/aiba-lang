//go:build js && wasm

// Motor da Aiba para o navegador. Roda dentro de um Web Worker.
package main

import (
	"encoding/json"
	"errors"
	"os"
	"syscall/js"

	"github.com/vitorneto43/aiba-lang/motor"
	"github.com/vitorneto43/aiba-lang/sessao"
)

func main() {
	g := js.Global()
	arqs := map[string][]byte{}
	s := &sessao.Sessao{Emite: func(e sessao.Evento) {
		b, _ := json.Marshal(e)
		g.Call("aibaEvento", string(b))
	}}
	s.Base = motor.Ambiente{
		Abre: func(n string) ([]byte, error) {
			if b, ok := arqs[n]; ok {
				return b, nil
			}
			return nil, os.ErrNotExist
		},
		Grava: func(n string, b []byte) error {
			if n == "" || len(n) > 100 {
				return errors.New("nome inválido")
			}
			arqs[n] = b
			u := g.Get("Uint8Array").New(len(b))
			js.CopyBytesToJS(u, b)
			g.Call("aibaGrava", n, u)
			return nil
		},
	}
	f := func(f func(a []js.Value) any) js.Func {
		return js.FuncOf(func(_ js.Value, a []js.Value) any { return f(a) })
	}
	g.Set("aiba", map[string]any{
		"versao": motor.Versao,
		"arquivo": f(func(a []js.Value) any {
			b := make([]byte, a[1].Length())
			js.CopyBytesToGo(b, a[1])
			arqs[a[0].String()] = b
			return nil
		}),
		"limpar": f(func([]js.Value) any { arqs = map[string][]byte{}; return nil }),
		"rodar": f(func(a []js.Value) any {
			var p []int
			json.Unmarshal([]byte(a[3].String()), &p)
			s.Rodar(a[0].String(), a[1].String(), a[2].Bool(), p)
			return nil
		}),
		"entrada":  f(func(a []js.Value) any { t := a[0].String(); go s.Entrada(t); return nil }),
		"passo":    f(func(a []js.Value) any { t := a[0].String(); go s.Passo(t); return nil }),
		"conversa": f(func(a []js.Value) any { t := a[0].String(); go s.Conversa(t); return nil }),
		"formatar": f(func(a []js.Value) any {
			t, err := motor.Formatar(a[0].String())
			if err != nil {
				return nil
			}
			return t
		}),
		"conferir": f(func(a []js.Value) any {
			b, _ := json.Marshal(sessao.Conferir(a[0].String()))
			return string(b)
		}),
	})
	g.Call("aibaPronta")
	select {}
}
