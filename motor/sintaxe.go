package motor

import (
	"math/big"
	"strconv"
	"strings"
)

/* ---------- árvore do programa ---------- */

type expr interface{}
type (
	eValor struct{ v any }
	eNome  struct {
		n string
		l int
	}
	eTextoF struct {
		partes []expr
		l      int
	}
	eParte struct {
		e   expr
		fmt string
	}
	eLista struct{ itens []expr }
	eTupla struct{ itens []expr }
	eDict  struct {
		ch, va []expr
		l      int
	}
	eCompr struct { // [x*2 for x in lista if x > 1]
		e, k   expr
		alvo   expr
		em, se expr
		dict   bool
		l      int
	}
	eUn struct {
		op string
		a  expr
		l  int
	}
	eBin struct {
		op   string
		a, b expr
		l    int
	}
	eE    struct{ a, b expr }
	eOu   struct{ a, b expr }
	eComp struct {
		ops []string
		es  []expr
		l   int
	}
	eSe   struct{ c, a, b expr }
	eAttr struct {
		o expr
		n string
		l int
	}
	eIndice struct {
		o, i expr
		l    int
	}
	eFatia struct {
		o, a, b, p expr
		l          int
	}
	eChama struct {
		f    expr
		args []expr
		kn   []string
		kv   []expr
		l    int
	}
	eEspalha struct{ e expr }
	eLambda  struct{ f *defFunc }
)
type opIA struct {
	n    string
	args []expr
	l    int
}
type param struct {
	n      string
	padrao expr
	resto  bool
}
type defFunc struct {
	nome   string
	ps     []param
	corpo  []cmd
	exp    expr
	l      int
	metodo bool
}
type cmd struct {
	l int
	c any
}
type (
	cExpr  struct{ e expr }
	cAtrib struct {
		alvos []expr
		e     expr
	}
	cMais struct {
		alvo expr
		op   string
		e    expr
	}
	cPrint struct {
		es       []expr
		solto    []bool // o próximo valor veio sem vírgula
		sep, fim expr
	}
	cSe struct {
		cs     []expr
		blocos [][]cmd
		senao  []cmd
	}
	cEnquanto struct {
		c     expr
		corpo []cmd
	}
	cPara struct {
		alvo, em expr
		corpo    []cmd
	}
	cFunc   struct{ f *defFunc }
	cClasse struct {
		nome  string
		pai   expr
		corpo []cmd
	}
	cRetorna struct{ e expr }
	cPara2   struct{ tipo ctl }
	cImporta struct {
		mod, como string
		nomes, cs []string
	}
	cGlobal struct{ ns []string }
	cTenta  struct {
		corpo, erro, fim []cmd
		nome             string
		temErro          bool
	}
	cLanca struct{ e expr }
	cIA    struct {
		nome string
		ops  []opIA
	}
	cDel    struct{ e expr }
	cAfirma struct{ c, m expr }
)

var reservadas = map[string]bool{}

func init() {
	for _, k := range strings.Fields("and or not in is if elif else while for def class return import from as break continue pass try except finally raise lambda global nonlocal del True False None assert") {
		reservadas[k] = true
	}
}

type analisador struct {
	ts       []token
	i        int
	comandos map[string]bool // nomes que podem ser chamados sem parênteses: soma 2 3
	mods     map[string]bool // módulos da própria pessoa
	metodos  map[string]bool // métodos que recebem algo: pessoa.falar "oi"
	funcArg  bool            // o próximo valor é uma função: map str lista
	cham     int             // dentro dos valores de uma função chamada sem parênteses
	arg      int             // dentro dos argumentos de uma chamada sem parênteses
	func_    int
	laco     int
}

func analisar(codigo string) (corpo []cmd, err error) {
	defer pega(&err)
	p := &analisador{ts: lexar(codigo, 1)}
	p.conhecer()
	corpo = p.bloco(false)
	return
}
func pega(err *error) {
	if r := recover(); r != nil {
		if e, ok := r.(*Erro); ok {
			*err = e
			return
		}
		panic(r)
	}
}

// conhecer faz uma primeira leitura, para saber quais nomes são funções e classes.
func (p *analisador) conhecer() {
	p.comandos, p.metodos, p.mods = map[string]bool{}, map[string]bool{}, map[string]bool{}
	for n := range embutidos {
		p.comandos[n] = true
	}
	for n := range metodosComArg {
		p.metodos[n] = true
	}
	for _, m := range modulos {
		for n, v := range m() {
			if b, ok := v.(*Embutida); ok && b.min > 0 {
				p.metodos[n] = true
			}
		}
	}
	ts := p.ts
	for i := 0; i+1 < len(ts); i++ {
		ini := i == 0 || ts[i-1].t == tLinha || (ts[i-1].t == tOp && (ts[i-1].s == "{" || ts[i-1].s == "}"))
		if ini && ts[i].t == tNome && !reservadas[ts[i].s] && ts[i+1].t == tOp && ts[i+1].s == "=" {
			if v := ts[min(i+2, len(ts)-1)]; v.t == tNome && (v.s == "lambda" || v.s == "ai_train" || v.s == "load_model") {
				p.comandos[ts[i].s] = true
			} else {
				delete(p.comandos, ts[i].s)
			}
		}
		if ts[i].t == tNome && ts[i].s == "for" && ts[i+1].t == tNome {
			delete(p.comandos, ts[i+1].s)
		}
	}
	for i := 0; i+1 < len(ts); i++ {
		if ts[i].t != tNome || ts[i+1].t != tNome {
			continue
		}
		if ts[i].s == "ai" && i+2 < len(ts) && ts[i+2].s == "{" {
			p.comandos[ts[i+1].s] = true
		}
		switch ts[i].s {
		case "def", "class":
			p.comandos[ts[i+1].s] = true
			if ts[i].s == "def" {
				for j := i + 2; j < len(ts) && ts[j].t != tLinha && ts[j].s != "{"; j++ {
					if ts[j].t == tNome && ts[j].s != "self" {
						p.metodos[ts[i+1].s] = true
						break
					}
				}
			}
		case "import":
			ult := i + 1
			for j := i + 1; j < len(ts) && ts[j].t != tLinha; j++ {
				if ts[j].t == tNome && ts[j].s != "aiba" {
					ult = j
				}
			}
			de := i // onde a linha começa: from pasta.modulo import x
			for de > 0 && ts[de-1].t != tLinha {
				de--
			}
			if ts[de].s != "from" {
				if _, pronto := modulos[ts[i+1].s]; !pronto {
					p.mods[ts[ult].s] = true
				}
				break
			}
			var pronto map[string]any
			if f, ok := modulos[ts[i-1].s]; ok && de == i-2 {
				pronto = f()
			}
			for j := i + 1; j < len(ts) && ts[j].t != tLinha; j++ {
				if ts[j].t != tNome || ts[j].s == "as" {
					continue
				}
				n := ts[j].s
				if ts[j+1].s == "as" {
					n = ts[j+2].s
				}
				if b, ok := pronto[ts[j].s].(*Embutida); pronto == nil || ok && b.min > 0 {
					p.comandos[n] = true
				}
				if n != ts[j].s {
					j += 2
				}
			}
		}
	}
}

func (p *analisador) t() token { return p.ts[p.i] }
func (p *analisador) prox() token {
	t := p.ts[p.i]
	if p.i < len(p.ts)-1 {
		p.i++
	}
	return t
}
func (p *analisador) op(s string) bool   { t := p.t(); return t.t == tOp && t.s == s }
func (p *analisador) nome(s string) bool { t := p.t(); return t.t == tNome && t.s == s }
func (p *analisador) comeOp(s string) bool {
	if p.op(s) {
		p.prox()
		return true
	}
	return false
}
func (p *analisador) comeNome(s string) bool {
	if p.nome(s) {
		p.prox()
		return true
	}
	return false
}
func (p *analisador) linhas() {
	for p.t().t == tLinha {
		p.prox()
	}
}
func mostraTok(t token) string {
	switch t.t {
	case tFim:
		return "o fim do programa"
	case tLinha:
		return "o fim da linha"
	case tTexto, tTextoF:
		return "o texto \"" + t.s + "\""
	}
	return "\"" + t.s + "\""
}
func (p *analisador) exige(s, onde string) {
	if !p.comeOp(s) {
		t := p.t()
		falha(t.linha, "", "faltou %q %s; achei %s", s, onde, mostraTok(t))
	}
}
func (p *analisador) identificador(oque string) string {
	t := p.t()
	if t.t != tNome {
		falha(t.linha, "", "esperava %s, mas achei %s", oque, mostraTok(t))
	}
	if reservadas[t.s] {
		falha(t.linha, "Escolha outro nome.", "%q é uma palavra da linguagem e não pode ser %s", t.s, oque)
	}
	p.prox()
	return t.s
}

func (p *analisador) bloco(chaves bool) []cmd {
	cs := []cmd{}
	if chaves {
		t := p.t()
		if t.t == tOp && t.s == ":" {
			falha(t.linha, "Na Aiba o bloco abre com { e fecha com }, em vez de dois pontos.", "aqui não vai \":\"")
		}
		if t.t == tLinha {
			k := p.i
			p.linhas()
			if !p.op("{") {
				p.i = k
			}
		}
		p.exige("{", "para abrir o bloco")
	}
	for {
		p.linhas()
		if chaves && p.comeOp("}") {
			return cs
		}
		if p.t().t == tFim {
			return cs
		}
		cs = append(cs, p.comando())
		if t := p.t(); t.t != tLinha && t.t != tFim && !(chaves && p.op("}")) {
			if ant := p.ts[p.i-1]; ant.t == tOp && ant.s == "}" {
				continue
			}
			d := ""
			if t.t == tOp && t.s == "=" {
				d = "Para comparar, use ==."
			} else if t.t == tOp && t.s == ":" {
				d = "Na Aiba o bloco abre com { e fecha com }, em vez de dois pontos."
			} else if t.t == tNome || t.t == tTexto || t.t == tNum {
				d = "Falta um operador, como + ou uma vírgula? Para chamar uma função, você também pode usar parênteses: nome(valor)."
			}
			falha(t.linha, d, "não esperava %s aqui", mostraTok(t))
		}
	}
}

func (p *analisador) comando() cmd {
	t := p.t()
	c := cmd{l: t.linha}
	if t.t == tNome {
		switch t.s {
		case "ai":
			if n := p.ts[p.i+1]; n.t == tNome && p.ts[p.i+2].t == tOp && p.ts[p.i+2].s == "{" {
				c.c = p.blocoIA()
				return c
			}
		case "def":
			p.prox()
			f := p.funcao()
			c.c = cFunc{f}
			return c
		case "class":
			p.prox()
			k := cClasse{nome: p.identificador("o nome da classe")}
			if p.comeOp("(") {
				if !p.op(")") {
					k.pai = p.expressao()
				}
				p.exige(")", "depois da classe mãe")
			} else if p.t().t == tNome {
				k.pai = eNome{p.prox().s, t.linha}
			}
			k.corpo = p.bloco(true)
			for _, x := range k.corpo {
				if f, ok := x.c.(cFunc); ok {
					f.f.metodo = true
					if len(f.f.ps) > 0 && f.f.ps[0].n == "self" {
						f.f.ps = f.f.ps[1:]
					}
				}
			}
			c.c = k
			return c
		case "if":
			p.prox()
			var s cSe
			for {
				s.cs = append(s.cs, p.condicao())
				s.blocos = append(s.blocos, p.bloco(true))
				k := p.i
				p.linhas()
				if p.comeNome("elif") {
					continue
				}
				if p.comeNome("else") {
					if p.comeNome("if") {
						continue
					}
					s.senao = p.bloco(true)
				} else {
					p.i = k
				}
				break
			}
			c.c = s
			return c
		case "elif", "else", "except", "finally":
			falha(t.linha, "", "este %q está solto: ele precisa vir logo depois do } do bloco anterior", t.s)
		case "while":
			p.prox()
			w := cEnquanto{c: p.condicao()}
			p.laco++
			w.corpo = p.bloco(true)
			p.laco--
			c.c = w
			return c
		case "for":
			p.prox()
			f := cPara{alvo: p.alvos()}
			if !p.comeNome("in") {
				falha(p.t().linha, "O formato é: for item in lista { ... }", "faltou o \"in\" do for")
			}
			f.em = p.condicao()
			p.laco++
			f.corpo = p.bloco(true)
			p.laco--
			c.c = f
			return c
		case "try":
			p.prox()
			var k cTenta
			k.corpo = p.bloco(true)
			i := p.i
			p.linhas()
			if p.comeNome("except") {
				k.temErro = true
				if p.t().t == tNome {
					k.nome = p.prox().s
					if p.comeNome("as") {
						k.nome = p.identificador("o nome do erro")
					}
				}
				k.erro = p.bloco(true)
				i = p.i
				p.linhas()
			}
			if p.comeNome("finally") {
				k.fim = p.bloco(true)
			} else {
				p.i = i
			}
			if !k.temErro && k.fim == nil {
				falha(t.linha, "O formato é: try { ... } except erro { ... }", "o try precisa de um except")
			}
			c.c = k
			return c
		case "return":
			p.prox()
			if p.func_ == 0 {
				falha(t.linha, "", "o return só funciona dentro de uma função")
			}
			r := cRetorna{}
			if !p.acabou() {
				r.e = p.listaExpr()
			}
			c.c = r
			return c
		case "break", "continue":
			p.prox()
			if p.laco == 0 {
				falha(t.linha, "", "o %s só funciona dentro de um while ou for", t.s)
			}
			c.c = cPara2{map[string]ctl{"break": ctlSai, "continue": ctlSegue}[t.s]}
			return c
		case "pass":
			p.prox()
			c.c = cExpr{eValor{nil}}
			return c
		case "global", "nonlocal":
			p.prox()
			g := cGlobal{}
			for {
				g.ns = append(g.ns, p.identificador("um nome"))
				if !p.comeOp(",") && p.t().t != tNome {
					break
				}
			}
			c.c = g
			return c
		case "raise":
			p.prox()
			r := cLanca{}
			if !p.acabou() {
				r.e = p.expressao()
			}
			c.c = r
			return c
		case "assert":
			p.prox()
			a := cAfirma{c: p.expressao()}
			if p.comeOp(",") {
				a.m = p.expressao()
			}
			c.c = a
			return c
		case "del":
			p.prox()
			c.c = cDel{p.posfixo()}
			return c
		case "import", "from":
			c.c = p.importa()
			return c
		case "with", "yield", "async", "await", "match":
			if n := p.ts[p.i+1]; n.t == tNome || n.t == tTexto {
				falha(t.linha, "", "%q ainda não existe na Aiba", t.s)
			}
		case "print":
			if n := p.ts[p.i+1]; !(n.t == tOp && (n.s == "=" || n.s == "." || (n.s == "(" && !n.espaco && p.fechaLinha(p.i+1)))) {
				p.prox()
				c.c = p.imprime()
				return c
			}
		}
	}
	e := p.listaExpr()
	t = p.t()
	if t.t == tOp && t.s == "=" {
		alvos := []expr{e}
		var v expr
		for p.comeOp("=") {
			v = p.listaExpr()
			alvos = append(alvos, v)
		}
		alvos = alvos[:len(alvos)-1]
		for _, a := range alvos {
			p.podeReceber(a, t.linha)
		}
		c.c = cAtrib{alvos, v}
		return c
	}
	if t.t == tOp && len(t.s) >= 2 && strings.HasSuffix(t.s, "=") && !strings.ContainsAny(t.s[:1], "=!<>") {
		p.prox()
		p.podeReceber(e, t.linha)
		c.c = cMais{e, strings.TrimSuffix(t.s, "="), p.listaExpr()}
		return c
	}
	// nome solto seguido de valores: chama a função guardada na variável
	if n, ok := e.(eNome); ok && p.comecaArg() {
		e = p.semParenteses(n, nil, t.linha)
	} else if n, ok := e.(eAttr); ok && p.comecaArg() {
		e = p.semParenteses(n, nil, t.linha)
	}
	c.c = cExpr{e}
	return c
}

// fechaLinha diz se o parêntese aberto em i fecha no fim do comando: print(a, b)
func (p *analisador) fechaLinha(i int) bool {
	n := 0
	for ; i < len(p.ts); i++ {
		if p.ts[i].t == tOp {
			switch p.ts[i].s {
			case "(", "[", "{":
				n++
			case ")", "]", "}":
				n--
				if n == 0 {
					u := p.ts[i+1]
					return u.t == tLinha || u.t == tFim || (u.t == tOp && u.s == "}")
				}
			}
		}
	}
	return false
}
func (p *analisador) acabou() bool {
	t := p.t()
	return t.t == tLinha || t.t == tFim || (t.t == tOp && t.s == "}")
}
func (p *analisador) condicao() expr {
	e := p.listaExpr()
	if t := p.t(); t.t == tOp && t.s == "=" {
		falha(t.linha, "Para comparar, use == (dois iguais). Um só = guarda um valor.", "um só \"=\" não compara")
	}
	return e
}
func (p *analisador) podeReceber(e expr, l int) {
	switch x := e.(type) {
	case eNome, eAttr, eIndice:
	case eTupla:
		for _, i := range x.itens {
			p.podeReceber(i, l)
		}
	case eLista:
		for _, i := range x.itens {
			p.podeReceber(i, l)
		}
	default:
		falha(l, "O nome fica do lado esquerdo: total = 10", "não dá para guardar um valor aqui")
	}
}
func (p *analisador) alvos() expr {
	var es []expr
	par := p.comeOp("(")
	for {
		t := p.t()
		if p.op("(") {
			es = append(es, p.alvos())
		} else {
			es = append(es, eNome{p.identificador("o nome da variável"), t.linha})
		}
		if !p.comeOp(",") {
			break
		}
	}
	if par {
		p.exige(")", "")
	}
	if len(es) == 1 {
		return es[0]
	}
	return eTupla{es}
}

func (p *analisador) imprime() cPrint {
	c := cPrint{}
	for !p.acabou() {
		if t := p.t(); t.t == tNome && (t.s == "sep" || t.s == "end") && p.ts[p.i+1].t == tOp && p.ts[p.i+1].s == "=" {
			p.prox()
			p.prox()
			e := p.expressao()
			if t.s == "sep" {
				c.sep = e
			} else {
				c.fim = e
			}
		} else {
			p.arg++
			c.es = append(c.es, p.expressao())
			c.solto = append(c.solto, !p.op(","))
			p.arg--
		}
		if p.comeOp(",") {
			continue
		}
		if !p.comecaArg() {
			break
		}
	}
	return c
}

// blocoIA lê: ai Nome { learn x y; layers 8 4; epochs 300 }
func (p *analisador) blocoIA() cIA {
	p.prox()
	k := cIA{nome: p.identificador("o nome da IA")}
	p.exige("{", "para abrir o bloco da IA")
	for {
		p.linhas()
		if p.comeOp("}") {
			return k
		}
		t := p.t()
		o := opIA{n: p.identificador("uma opção da IA"), l: t.linha}
		p.comeOp("=")
		p.ts[p.i].espaco = true
		p.arg++
		for !p.acabou() {
			o.args = append(o.args, p.expressao())
			if p.comeOp(",") {
				p.ts[p.i].espaco = true
			}
		}
		p.arg--
		if len(o.args) == 0 {
			falha(t.linha, "", "faltou o valor de %q", o.n)
		}
		k.ops = append(k.ops, o)
	}
}

func (p *analisador) importa() cImporta {
	t := p.prox()
	c := cImporta{}
	mod := func() string {
		if p.t().t == tTexto {
			return strings.TrimSuffix(p.prox().s, ".aiba")
		}
		s := p.identificador("o nome do módulo")
		for p.comeOp(".") {
			q := p.identificador("o nome do módulo")
			if q != "aiba" {
				s += "/" + q
			}
		}
		return s
	}
	c.mod = mod()
	if t.s == "from" {
		if !p.comeNome("import") {
			falha(t.linha, "O formato é: from math import sqrt", "faltou o import")
		}
		for {
			if p.op("*") {
				p.prox()
				c.nomes = append(c.nomes, "*")
				c.cs = append(c.cs, "*")
				break
			}
			n := p.identificador("o que importar")
			k := n
			if p.comeNome("as") {
				k = p.identificador("o novo nome")
			}
			c.nomes = append(c.nomes, n)
			c.cs = append(c.cs, k)
			if !p.comeOp(",") {
				break
			}
		}
		return c
	}
	c.como = c.mod[strings.LastIndex(c.mod, "/")+1:]
	if p.comeNome("as") {
		c.como = p.identificador("o novo nome")
	}
	return c
}

func (p *analisador) funcao() *defFunc {
	l := p.t().linha
	f := &defFunc{l: l, nome: p.identificador("o nome da função")}
	par := p.comeOp("(")
	f.ps = p.params(func() bool { return p.op("{") || p.op(")") || p.op(":") || p.t().t == tLinha })
	if par {
		p.exige(")", "depois dos parâmetros")
	}
	if p.comeOp("->") {
		p.expressao()
	}
	la := p.laco
	p.laco = 0
	p.func_++
	f.corpo = p.bloco(true)
	p.func_--
	p.laco = la
	return f
}
func (p *analisador) params(fim func() bool) []param {
	var ps []param
	for !fim() {
		q := param{resto: p.comeOp("*")}
		q.n = p.identificador("o nome do parâmetro")
		if p.comeOp("=") {
			p.arg++
			q.padrao = p.expressao()
			p.arg--
		}
		ps = append(ps, q)
		p.comeOp(",")
	}
	return ps
}

/* ---------- expressões ---------- */

func (p *analisador) listaExpr() expr {
	e := p.expressao()
	if !p.op(",") {
		return e
	}
	es := []expr{e}
	for p.comeOp(",") {
		if p.acabou() || p.op("=") || p.op(")") {
			break
		}
		es = append(es, p.expressao())
	}
	return eTupla{es}
}

func (p *analisador) expressao() expr {
	if p.nome("lambda") {
		l := p.prox().linha
		f := &defFunc{nome: "lambda", l: l}
		f.ps = p.params(func() bool { return p.op(":") || p.t().t == tLinha })
		p.exige(":", "depois dos parâmetros do lambda")
		f.exp = p.expressao()
		return eLambda{f}
	}
	a := p.ou()
	if p.nome("if") {
		p.prox()
		c := p.ou()
		if !p.comeNome("else") {
			falha(p.t().linha, "O formato é: valor1 if condição else valor2", "faltou o else desta expressão")
		}
		return eSe{c, a, p.expressao()}
	}
	return a
}
func (p *analisador) ou() expr {
	a := p.e()
	for p.comeNome("or") {
		a = eOu{a, p.e()}
	}
	return a
}
func (p *analisador) e() expr {
	a := p.nao()
	for p.comeNome("and") {
		a = eE{a, p.nao()}
	}
	return a
}
func (p *analisador) nao() expr {
	if t := p.t(); p.comeNome("not") {
		return eUn{"not", p.nao(), t.linha}
	}
	return p.compara()
}
func (p *analisador) compara() expr {
	a := p.soma()
	c := eComp{es: []expr{a}}
	for {
		t := p.t()
		op := ""
		if t.t == tOp && (t.s == "==" || t.s == "!=" || t.s == "<" || t.s == ">" || t.s == "<=" || t.s == ">=") {
			op = t.s
			p.prox()
		} else if p.nome("in") {
			op = "in"
			p.prox()
		} else if p.nome("not") && p.ts[p.i+1].s == "in" {
			op = "not in"
			p.prox()
			p.prox()
		} else if p.nome("is") {
			op = "is"
			p.prox()
			if p.comeNome("not") {
				op = "is not"
			}
		} else {
			break
		}
		c.l = t.linha
		c.ops = append(c.ops, op)
		c.es = append(c.es, p.soma())
	}
	if len(c.ops) == 0 {
		return a
	}
	return c
}
func (p *analisador) soma() expr {
	a := p.vezes()
	for {
		t := p.t()
		if t.t != tOp || (t.s != "+" && t.s != "-") {
			return a
		}
		// dentro de chamada sem parênteses, "f a -1" é conta; avisa quem lê o guia
		p.prox()
		a = eBin{t.s, a, p.vezes(), t.linha}
	}
}
func (p *analisador) vezes() expr {
	a := p.unario()
	for {
		t := p.t()
		if t.t != tOp || (t.s != "*" && t.s != "/" && t.s != "//" && t.s != "%") {
			return a
		}
		p.prox()
		a = eBin{t.s, a, p.unario(), t.linha}
	}
}
func (p *analisador) unario() expr {
	if t := p.t(); t.t == tOp && (t.s == "-" || t.s == "+") {
		p.prox()
		a := p.unario()
		if v, ok := a.(eValor); ok && t.s == "-" {
			switch n := v.v.(type) {
			case int64:
				return eValor{-n}
			case float64:
				return eValor{-n}
			}
		}
		return eUn{t.s, a, t.linha}
	}
	a := p.posfixo()
	if t := p.t(); p.comeOp("**") {
		return eBin{"**", a, p.unario(), t.linha}
	}
	return a
}

// comecaArg diz se o próximo item da linha pode ser um valor passado sem parênteses.
func (p *analisador) comecaArg() bool {
	t := p.t()
	if !t.espaco {
		return false
	}
	switch t.t {
	case tNum, tTexto, tTextoF:
		return true
	case tNome:
		return !reservadas[t.s] || t.s == "True" || t.s == "False" || t.s == "None" || t.s == "lambda" || (t.s == "not" && p.ts[p.i+1].s != "in")
	case tOp:
		return t.s == "[" || t.s == "("
	}
	return false
}
func (p *analisador) chamavel(e expr) bool {
	switch x := e.(type) {
	case eNome:
		// em "map dobro lista", dobro é um valor, e não uma chamada
		if p.cham > 0 && (embutidos[x.n] == nil || p.funcArg) {
			return false
		}
		return p.comandos[x.n]
	case eAttr:
		if m, ok := x.o.(eNome); ok && p.mods[m.n] || p.arg == 0 {
			return true // fora do print, um valor depois do nome só pode ser chamada
		}
		return p.metodos[x.n]
	}
	return false
}
func (p *analisador) semParenteses(f expr, antes []expr, l int) expr {
	c := eChama{f: f, args: antes, l: l}
	p.arg++
	p.cham++
	fa := p.funcArg
	if n, ok := f.(eNome); ok {
		p.funcArg = (n.n == "map" || n.n == "filter") && len(antes) == 0
	}
	defer func() { p.cham--; p.funcArg = fa }()
	for p.comecaArg() {
		if t := p.t(); t.t == tNome && p.ts[p.i+1].t == tOp && p.ts[p.i+1].s == "=" {
			p.prox()
			p.prox()
			c.kn = append(c.kn, t.s)
			c.kv = append(c.kv, p.expressao())
		} else {
			c.args = append(c.args, p.expressao())
		}
		p.funcArg = false
		if p.op(",") && p.arg == 1 {
			p.prox()
			if p.t().t == tLinha {
				p.linhas()
			}
			p.ts[p.i].espaco = true
			if !p.comecaArg() && !p.op("-") && !p.op("{") {
				falha(p.t().linha, "", "depois da vírgula faltou um valor")
			}
			if p.op("-") || p.op("{") {
				c.args = append(c.args, p.expressao())
			}
		}
	}
	p.arg--
	return c
}

func (p *analisador) posfixo() expr {
	e := p.atomo()
	for {
		t := p.t()
		if t.t == tOp {
			switch {
			case t.s == "." && p.ts[p.i+1].t == tNome:
				p.prox()
				e = eAttr{e, p.prox().s, t.linha}
				continue
			case t.s == "(" && !(t.espaco && p.arg > 0 && !p.chamavel(e)):
				if _, ok := e.(eValor); ok {
					return e
				}
				p.prox()
				c := p.argumentos(e, t.linha)
				if t.espaco && p.chamavel(e) && len(c.args) == 1 && len(c.kn) == 0 && p.comecaArg() {
					return p.semParenteses(e, c.args, t.linha)
				}
				e = c
				continue
			case t.s == "[" && !(t.espaco && (p.arg > 0 || p.chamavel(e))):
				p.prox()
				e = p.indice(e, t.linha)
				continue
			}
		}
		if p.chamavel(e) {
			if p.comecaArg() {
				return p.semParenteses(e, nil, t.linha)
			}
			// abs -5: o sinal está colado no número
			if t.t == tOp && t.s == "-" && t.espaco && !p.ts[p.i+1].espaco {
				p.arg++
				a := p.unario()
				p.arg--
				return p.semParenteses(e, []expr{a}, t.linha)
			}
		}
		return e
	}
}
func (p *analisador) argumentos(f expr, l int) eChama {
	c := eChama{f: f, l: l}
	g, h, fa := p.arg, p.cham, p.funcArg
	p.arg, p.cham, p.funcArg = 0, 0, false
	defer func() { p.cham, p.funcArg = h, fa }()
	for !p.op(")") {
		t := p.t()
		if t.t == tNome && p.ts[p.i+1].t == tOp && p.ts[p.i+1].s == "=" {
			p.prox()
			p.prox()
			c.kn = append(c.kn, t.s)
			c.kv = append(c.kv, p.expressao())
		} else if p.comeOp("*") {
			c.args = append(c.args, eEspalha{p.expressao()})
		} else {
			e := p.expressao()
			if p.nome("for") {
				e = p.compreensao(e, nil, false)
			}
			c.args = append(c.args, e)
		}
		if !p.comeOp(",") {
			break
		}
	}
	p.exige(")", "para fechar os parênteses")
	p.arg = g
	return c
}
func (p *analisador) indice(o expr, l int) expr {
	g, h, fa := p.arg, p.cham, p.funcArg
	p.arg, p.cham, p.funcArg = 0, 0, false
	defer func() { p.arg, p.cham, p.funcArg = g, h, fa }()
	var a, b, s expr
	fatia := false
	if !p.op(":") {
		a = p.listaExpr()
	}
	if p.comeOp(":") {
		fatia = true
		if !p.op("]") && !p.op(":") {
			b = p.expressao()
		}
		if p.comeOp(":") && !p.op("]") {
			s = p.expressao()
		}
	}
	p.exige("]", "para fechar o colchete")
	if fatia {
		return eFatia{o, a, b, s, l}
	}
	return eIndice{o, a, l}
}
func (p *analisador) compreensao(e, k expr, dict bool) expr {
	l := p.prox().linha
	c := eCompr{e: e, k: k, dict: dict, l: l, alvo: p.alvos()}
	if !p.comeNome("in") {
		falha(l, "", "faltou o \"in\"")
	}
	c.em = p.ou()
	if p.comeNome("if") {
		c.se = p.ou()
	}
	return c
}

func (p *analisador) atomo() expr {
	t := p.t()
	g, h, fa := p.arg, p.cham, p.funcArg
	switch t.t {
	case tNum:
		p.prox()
		if !strings.ContainsAny(t.s, ".eE") {
			if n, err := strconv.ParseInt(t.s, 10, 64); err == nil {
				return eValor{n}
			}
			b, _ := new(big.Int).SetString(t.s, 10)
			return eValor{b}
		}
		f, _ := strconv.ParseFloat(t.s, 64)
		return eValor{f}
	case tTexto, tTextoF:
		var partes []expr
		tudo := ""
		f := false
		for p.t().t == tTexto || (p.t().t == tTextoF && (len(partes) == 0 && tudo == "" || !p.t().espaco)) {
			x := p.t()
			if len(partes)+len(tudo) > 0 && x.espaco {
				break
			}
			p.prox()
			if x.t == tTextoF {
				f = true
				partes = append(partes, p.textoF(x)...)
			} else {
				tudo += x.s
				partes = append(partes, eValor{x.s})
			}
			if tudo == "" && len(partes) == 0 {
				break
			}
			if n := p.t(); n.espaco {
				break
			}
		}
		if !f {
			return eValor{tudo}
		}
		return eTextoF{partes, t.linha}
	case tNome:
		switch t.s {
		case "True":
			p.prox()
			return eValor{true}
		case "False":
			p.prox()
			return eValor{false}
		case "None":
			p.prox()
			return eValor{nil}
		case "lambda", "not":
			return p.expressao()
		}
		if reservadas[t.s] {
			falha(t.linha, "", "não esperava %q aqui", t.s)
		}
		p.prox()
		return eNome{t.s, t.linha}
	case tOp:
		p.arg, p.cham, p.funcArg = 0, 0, false
		defer func() { p.arg, p.cham, p.funcArg = g, h, fa }()
		switch t.s {
		case "(":
			p.prox()
			if p.comeOp(")") {
				return eTupla{}
			}
			e := p.listaExpr()
			if p.nome("for") {
				e = p.compreensao(e, nil, false)
			}
			p.exige(")", "para fechar os parênteses")
			return e
		case "[":
			p.prox()
			l := eLista{}
			for !p.op("]") {
				e := p.expressao()
				if p.nome("for") {
					c := p.compreensao(e, nil, false)
					p.exige("]", "para fechar a lista")
					return c
				}
				l.itens = append(l.itens, e)
				if !p.comeOp(",") {
					break
				}
			}
			if x := p.t(); !p.op("]") && x.t != tFim {
				falha(x.linha, "Separe os itens da lista com vírgula: [1, 2, 3]", "não esperava %s dentro da lista", mostraTok(x))
			}
			p.exige("]", "para fechar a lista")
			return l
		case "{":
			p.prox()
			d := eDict{l: t.linha}
			for {
				p.linhas()
				if p.op("}") {
					break
				}
				k := p.expressao()
				p.linhas()
				p.exige(":", "entre a chave e o valor do dicionário")
				p.linhas()
				v := p.expressao()
				if p.nome("for") {
					c := p.compreensao(v, k, true)
					p.linhas()
					p.exige("}", "para fechar o dicionário")
					return c
				}
				d.ch = append(d.ch, k)
				d.va = append(d.va, v)
				p.linhas()
				if !p.comeOp(",") {
					break
				}
			}
			p.linhas()
			p.exige("}", "para fechar o dicionário")
			return d
		}
	}
	d := ""
	if t.t == tLinha || t.t == tFim {
		d = "Parece que a linha ficou pela metade."
	}
	falha(t.linha, d, "esperava um valor, mas achei %s", mostraTok(t))
	return nil
}

// textoF separa f"Olá, {nome}" em pedaços.
func (p *analisador) textoF(t token) []expr {
	var ps []expr
	cs := []rune(t.s)
	var b strings.Builder
	guarda := func() {
		if b.Len() > 0 {
			ps = append(ps, eValor{b.String()})
			b.Reset()
		}
	}
	for i := 0; i < len(cs); i++ {
		c := cs[i]
		if (c == '{' || c == '}') && i+1 < len(cs) && cs[i+1] == c {
			b.WriteRune(c)
			i++
			continue
		}
		if c == '}' {
			falha(t.linha, "Para escrever a chave no texto, use }}.", "tem um } sobrando no texto")
		}
		if c != '{' {
			b.WriteRune(c)
			continue
		}
		guarda()
		n, f, dois := 0, i+1, -1
		var asp rune
		for ; f < len(cs); f++ {
			x := cs[f]
			if asp != 0 {
				if x == asp {
					asp = 0
				}
				continue
			}
			if x == '"' || x == '\'' {
				asp = x
			} else if x == '(' || x == '[' || x == '{' {
				n++
			} else if x == '}' && n == 0 {
				break
			} else if x == ')' || x == ']' || x == '}' {
				n--
			} else if x == ':' && n == 0 && dois < 0 {
				dois = f
			}
		}
		if f >= len(cs) {
			falha(t.linha, "", "faltou fechar a chave } dentro do texto")
		}
		fim, form := f, ""
		if dois >= 0 {
			fim, form = dois, string(cs[dois+1:f])
		}
		q := &analisador{ts: lexar(string(cs[i+1:fim]), t.linha), comandos: p.comandos, metodos: p.metodos, mods: p.mods}
		e := q.expressao()
		if !q.acabou() {
			falha(t.linha, "", "não entendi o que está entre { e } no texto")
		}
		ps = append(ps, eParte{e, form})
		i = f
	}
	guarda()
	return ps
}
