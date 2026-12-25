package motor

import "strings"

// Formatar arruma os espaços do começo das linhas, sem mudar o que o programa faz.
func Formatar(codigo string) (s string, err error) {
	defer pega(&err)
	codigo = strings.ReplaceAll(codigo, "\r\n", "\n")
	ts := lexar(codigo, 1)
	ls := strings.Split(codigo, "\n")
	// linhas que ficam dentro de um texto """ não mudam
	dentro := make([]bool, len(ls)+2)
	for i, t := range ts {
		if (t.t == tTexto || t.t == tTextoF) && i+1 < len(ts) {
			fim := t.linha + strings.Count(t.s, "\n")
			for l := t.linha + 1; l <= fim && l < len(dentro); l++ {
				dentro[l] = true
			}
		}
	}
	fecha, soma := make([]int, len(ls)+2), make([]int, len(ls)+2)
	visto := make([]bool, len(ls)+2)
	for _, t := range ts {
		if t.t == tLinha || t.t == tFim {
			continue
		}
		if t.t == tOp && strings.Contains("([{", t.s) && len(t.s) == 1 {
			soma[t.linha]++
			visto[t.linha] = true
		} else if t.t == tOp && strings.Contains(")]}", t.s) && len(t.s) == 1 {
			soma[t.linha]--
			if !visto[t.linha] {
				fecha[t.linha]++
			}
		} else {
			visto[t.linha] = true
		}
	}
	var b strings.Builder
	n, vazias := 0, 0
	for i, l := range ls {
		k := i + 1
		if dentro[k] {
			b.WriteString(l + "\n")
			vazias = 0
			n = max(0, n+soma[k])
			continue
		}
		t := strings.TrimSpace(l)
		if t == "" {
			vazias++
			continue
		}
		if vazias > 0 && b.Len() > 0 {
			b.WriteString("\n")
		}
		vazias = 0
		if k+1 < len(dentro) && dentro[k+1] {
			t = strings.TrimLeft(l, " \t") // o fim da linha faz parte do texto
		}
		b.WriteString(strings.Repeat("    ", max(0, n-fecha[k])) + t + "\n")
		n = max(0, n+soma[k])
	}
	return b.String(), nil
}
