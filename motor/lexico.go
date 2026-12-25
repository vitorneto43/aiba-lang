// Package motor é o coração da linguagem Aiba: lê o código, entende e executa.
package motor

import (
	"fmt"
	"strings"
	"unicode"
)

type tipoTok int

const (
	tFim tipoTok = iota
	tLinha
	tNome
	tNum
	tTexto
	tTextoF
	tOp
)

type token struct {
	t      tipoTok
	s      string
	linha  int
	espaco bool // havia espaço antes
}

// Erro é um erro de escrita ou de execução, sempre em português e com a linha.
type Erro struct {
	Msg, Dica, Arquivo string
	Linha              int
	Valor              any
}

func (e *Erro) Error() string {
	s := e.Msg
	if e.Linha > 0 {
		s = fmt.Sprintf("Erro na linha %d: %s", e.Linha, e.Msg)
		if e.Arquivo != "" {
			s = fmt.Sprintf("Erro em %s, linha %d: %s", e.Arquivo, e.Linha, e.Msg)
		}
	}
	if e.Dica != "" {
		s += "\nDica: " + e.Dica
	}
	return s
}

func falha(linha int, dica, f string, a ...any) {
	panic(&Erro{Msg: fmt.Sprintf(f, a...), Dica: dica, Linha: linha})
}

var ops3 = []string{"**=", "//="}
var ops2 = []string{"**", "//", "==", "!=", "<=", ">=", "+=", "-=", "*=", "/=", "%=", "->"}

func digito(r rune) bool  { return r >= '0' && r <= '9' }
func ehLetra(r rune) bool { return r == '_' || unicode.IsLetter(r) }

func lexar(codigo string, linha int) []token {
	cs := []rune(strings.ReplaceAll(strings.TrimPrefix(codigo, "\ufeff"), "\r\n", "\n"))
	var ts []token
	var pilha []rune
	var abre []int
	esp := true
	põe := func(t tipoTok, s string, l int) { ts = append(ts, token{t, s, l, esp}); esp = false }
	i := 0
	for i < len(cs) {
		c := cs[i]
		switch {
		case c == '\n' || c == ';':
			if len(pilha) == 0 || pilha[len(pilha)-1] == '{' {
				põe(tLinha, "", linha)
			}
			if c == '\n' {
				linha++
			}
			esp = true
			i++
		case c == '\\' && i+1 < len(cs) && cs[i+1] == '\n':
			i += 2
			linha++
			esp = true
		case unicode.IsSpace(c) || c == '\u200b':
			esp = true
			i++
		case c == '#':
			for i < len(cs) && cs[i] != '\n' {
				i++
			}
		case c == '"' || c == '\'' || ((c == 'f' || c == 'F') && i+1 < len(cs) && (cs[i+1] == '"' || cs[i+1] == '\'')):
			t := tTexto
			if c == 'f' || c == 'F' {
				t = tTextoF
				i++
			}
			l0 := linha
			s, n, nl := lerTexto(cs, i, linha, t == tTextoF)
			i = n
			linha += nl
			põe(t, s, l0)
		case c == '“' || c == '”' || c == '‘' || c == '’':
			falha(linha, `Apague e digite de novo com a tecla de aspas: "assim".`, "estas aspas curvas (%c) não valem no código", c)
		case digito(c) || (c == '.' && i+1 < len(cs) && digito(cs[i+1])):
			j := i
			ponto, exp := false, false
			for j < len(cs) {
				d := cs[j]
				if d >= '0' && d <= '9' || d == '_' {
					j++
				} else if d == '.' && !ponto && !exp && !(j+1 < len(cs) && ehLetra(cs[j+1])) {
					ponto = true
					j++
				} else if (d == 'e' || d == 'E') && !exp && j+1 < len(cs) && (digito(cs[j+1]) || ((cs[j+1] == '-' || cs[j+1] == '+') && j+2 < len(cs) && digito(cs[j+2]))) {
					exp = true
					j += 2
				} else {
					break
				}
			}
			if j < len(cs) && ehLetra(cs[j]) {
				falha(linha, "Nomes não podem começar com número.", "não entendi %q", string(cs[i:j+1]))
			}
			põe(tNum, strings.ReplaceAll(string(cs[i:j]), "_", ""), linha)
			i = j
		case ehLetra(c):
			j := i
			for j < len(cs) && (ehLetra(cs[j]) || unicode.IsDigit(cs[j])) {
				j++
			}
			põe(tNome, string(cs[i:j]), linha)
			i = j
		default:
			op := ""
			for _, o := range ops3 {
				if strings.HasPrefix(string(cs[i:min(i+3, len(cs))]), o) {
					op = o
				}
			}
			if op == "" {
				for _, o := range ops2 {
					if string(cs[i:min(i+2, len(cs))]) == o {
						op = o
					}
				}
			}
			if op == "" {
				if !strings.ContainsRune("+-*/%=<>()[]{},.:", c) {
					falha(linha, "", "não conheço o símbolo %q", string(c))
				}
				op = string(c)
			}
			switch c {
			case '(', '[', '{':
				pilha = append(pilha, c)
				abre = append(abre, linha)
			case ')', ']', '}':
				par := map[rune]rune{')': '(', ']': '[', '}': '{'}[c]
				if len(pilha) == 0 {
					falha(linha, "", "tem um %q sobrando", string(c))
				}
				if u := pilha[len(pilha)-1]; u != par {
					falha(linha, "", "o %q aberto na linha %d não foi fechado", string(u), abre[len(abre)-1])
				}
				pilha = pilha[:len(pilha)-1]
				abre = abre[:len(abre)-1]
			}
			põe(tOp, op, linha)
			i += len([]rune(op))
		}
	}
	if len(pilha) > 0 {
		falha(abre[len(abre)-1], "", "o %q aberto aqui não foi fechado", string(pilha[len(pilha)-1]))
	}
	põe(tLinha, "", linha)
	põe(tFim, "", linha)
	return ts
}

// lerTexto devolve o conteúdo, a posição depois da aspa final e quantas linhas passou.
func lerTexto(cs []rune, i, linha int, cru bool) (string, int, int) {
	a := cs[i]
	tripla := i+2 < len(cs) && cs[i+1] == a && cs[i+2] == a
	if tripla {
		i += 3
	} else {
		i++
	}
	var b strings.Builder
	nl := 0
	fundo := 0
	for i < len(cs) {
		c := cs[i]
		if fundo == 0 {
			if tripla && c == a && i+2 < len(cs) && cs[i+1] == a && cs[i+2] == a {
				return b.String(), i + 3, nl
			}
			if !tripla && c == a {
				return b.String(), i + 1, nl
			}
		}
		if c == '\n' {
			if !tripla {
				break
			}
			nl++
		}
		if cru && c == '{' {
			fundo++
		} else if cru && c == '}' && fundo > 0 {
			fundo--
		}
		if c == '\\' && i+1 < len(cs) && fundo == 0 {
			i++
			switch cs[i] {
			case 'n':
				b.WriteRune('\n')
			case 't':
				b.WriteRune('\t')
			case 'r':
				b.WriteRune('\r')
			case '\n':
				nl++
			case '\\', '\'', '"':
				b.WriteRune(cs[i])
			default:
				b.WriteRune('\\')
				b.WriteRune(cs[i])
			}
			i++
			continue
		}
		b.WriteRune(c)
		i++
	}
	falha(linha, "", "faltou fechar as aspas deste texto")
	return "", 0, 0
}
