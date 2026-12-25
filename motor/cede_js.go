//go:build js

package motor

import "time"

// No navegador tudo roda numa fila só: de vez em quando é preciso dar a vez, para a tela receber os textos.
// a pilha do navegador é menor
const limiteFundo = 1000

var ultimo time.Time

func cede(n int) {
	if n&4095 != 0 {
		return
	}
	if time.Since(ultimo) > 60*time.Millisecond {
		time.Sleep(time.Millisecond)
		ultimo = time.Now()
	}
}
