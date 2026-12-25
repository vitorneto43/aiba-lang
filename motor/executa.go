package motor

import (
	"errors"
	"fmt"
	"math/big"
	"os"
	"path"
	"strings"
	"sync"
	"sync/atomic"
	"unicode/utf8"
)

type ctl int

const (
	ctlNada ctl = iota
	ctlSai
	ctlSegue
	ctlVolta
)

// Ambiente liga o motor ao mundo de fora: terminal, IDE ou navegador.
type Ambiente struct {
	Escreve func(s string)
	Le      func(pergunta string) (string, bool)
	Abre    func(nome string) ([]byte, error)
	Grava   func(nome string, b []byte) error
	Dorme   func(segundos float64)
	Grafico func(g Graf)
	Passo   func(p Passo)                                                         // modo depurar: chamado antes de cada linha
	Pede    func(url, chave string, corpo []byte) (status int, r []byte, e error) // para ai_ask
	Pacote  func(nome string) (arquivo string, b []byte, e error)                 // pacotes instalados no ambiente
	Python  func() (Ponte, error)                                                 // abre um Python ao lado
	Imagem  func(png []byte)                                                      // figura feita no Python
	Var     func(nome string) string                                              // variáveis do sistema
}
type Graf struct {
	Titulo string    `json:"titulo"`
	Tipo   string    `json:"tipo"`
	X      []float64 `json:"x"`
	Y      []float64 `json:"y"`
	Nomes  []string  `json:"nomes,omitempty"`
}
type Passo struct {
	Linha int         `json:"linha"`
	Vars  [][2]string `json:"vars"`
}

type escopo struct {
	v     map[string]any
	pai   *escopo // função de fora
	glob  *escopo
	fora  map[string]*escopo // global e nonlocal
	nome  string
	volta any
}

type Motor struct {
	Amb    Ambiente
	parar  atomic.Bool
	fundo  int
	mods   map[string]*Modulo
	arq    string
	raiz   string // pasta do programa principal
	g      *escopo
	sorte  *sorteio
	py     *python
	muPy   sync.Mutex
	passos int
}

var ErroParado = errors.New("programa parado")

func Novo(a Ambiente) *Motor {
	if a.Escreve == nil {
		a.Escreve = func(s string) { fmt.Print(s) }
	}
	return &Motor{Amb: a, mods: map[string]*Modulo{}, sorte: novoSorteio()}
}
func (x *Motor) Parar() {
	x.parar.Store(true)
	x.muPy.Lock()
	defer x.muPy.Unlock()
	if x.py != nil {
		x.py.p.Mata()
	}
}

// Conferir só lê o código, sem executar. Devolve nil se estiver tudo certo.
func Conferir(codigo string) error { _, e := analisar(codigo); return e }

// Rodar executa um programa inteiro.
func (x *Motor) Rodar(codigo, arquivo string) (err error) {
	p, err := analisar(codigo)
	if err != nil {
		return err
	}
	if x.g == nil {
		x.g = &escopo{v: map[string]any{}}
		x.g.glob = x.g
	}
	x.arq = arquivo
	x.raiz = path.Dir(strings.ReplaceAll(arquivo, "\\", "/"))
	x.fundo = 0
	defer func() {
		if r := recover(); r != nil {
			if r == any(ErroParado) {
				err = ErroParado
				return
			}
			if e, ok := r.(*Erro); ok {
				err = e
				return
			}
			err = &Erro{Msg: fmt.Sprintf("algo inesperado no motor da Aiba (%v)", r)}
		}
	}()
	x.bloco(p, x.g)
	return nil
}

func (x *Motor) bloco(cs []cmd, e *escopo) ctl {
	for i := range cs {
		if r := x.cmd(&cs[i], e); r != ctlNada {
			return r
		}
	}
	return ctlNada
}

// na põe a linha nos erros que ainda não têm
func na(l int) {
	if r := recover(); r != nil {
		if e, ok := r.(*Erro); ok && e.Linha == 0 {
			e.Linha = l
		}
		panic(r)
	}
}
func (x *Motor) confere() {
	if x.parar.Load() {
		panic(ErroParado)
	}
}

func (x *Motor) cmd(c *cmd, e *escopo) ctl {
	x.passos++
	if x.passos&255 == 0 {
		x.confere()
		cede(x.passos)
	}
	if x.Amb.Passo != nil && x.g == e.glob {
		x.Amb.Passo(Passo{c.l, x.vars(e)})
		x.confere()
	}
	switch k := c.c.(type) {
	case cExpr:
		x.soltar(k.e, e, c.l)
	case cAtrib:
		v := x.val(k.e, e, c.l)
		for _, a := range k.alvos {
			x.guardar(a, v, e, c.l)
		}
	case cMais:
		x.mais(k, e, c.l)
	case cPrint:
		var b strings.Builder
		sep, fim := " ", "\n"
		if k.sep != nil {
			sep = Texto(x.val(k.sep, e, c.l))
		}
		if k.fim != nil {
			fim = Texto(x.val(k.fim, e, c.l))
		}
		for i := 0; i < len(k.es); i++ {
			if i > 0 {
				b.WriteString(sep)
			}
			v := x.val(k.es[i], e, c.l)
			// print bot.responder "oi": o método veio de outro arquivo, então só dá para saber agora
			if m := deFora(v); m && k.solto[i] && i+1 < len(k.es) {
				var as []any
				for k.solto[i] && i+1 < len(k.es) {
					i++
					as = append(as, x.val(k.es[i], e, c.l))
				}
				v = x.chamar(v, as, nil, c.l)
			}
			if f, ok := v.(*Funcao); ok && len(f.def.ps) == 0 {
				v = x.chamar(f, nil, nil, c.l)
			}
			b.WriteString(x.texto(v, c.l))
		}
		x.Amb.Escreve(b.String() + fim)
	case cSe:
		for i, q := range k.cs {
			if x.verd(x.val(q, e, c.l), c.l) {
				return x.bloco(k.blocos[i], e)
			}
		}
		return x.bloco(k.senao, e)
	case cEnquanto:
		for x.verd(x.val(k.c, e, c.l), c.l) {
			x.passos++
			if x.passos&255 == 0 {
				x.confere()
				cede(x.passos)
			}
			if r := x.bloco(k.corpo, e); r == ctlSai {
				break
			} else if r == ctlVolta {
				return r
			}
		}
	case cPara:
		sai := ctlNada
		x.percorrer(x.val(k.em, e, c.l), c.l, func(v any) bool {
			x.guardar(k.alvo, v, e, c.l)
			r := x.bloco(k.corpo, e)
			if r == ctlVolta {
				sai = r
			}
			return r != ctlSai && r != ctlVolta
		})
		return sai
	case cFunc:
		e.v[k.f.nome] = x.criar(k.f, e, c.l)
	case cClasse:
		x.classe(k, e, c.l)
	case cIA:
		x.guardar(eNome{k.nome, c.l}, x.criarIA(k, e, c.l), e, c.l)
	case cRetorna:
		e.volta = nil
		if k.e != nil {
			e.volta = x.val(k.e, e, c.l)
		}
		return ctlVolta
	case cPara2:
		return k.tipo
	case cImporta:
		x.importar(k, e, c.l)
	case cGlobal:
		if e == e.glob {
			break
		}
		if e.fora == nil {
			e.fora = map[string]*escopo{}
		}
		for _, n := range k.ns {
			a := e.glob
			for q := e.pai; q != nil; q = q.pai {
				if _, ok := q.v[n]; ok {
					a = q
					break
				}
			}
			e.fora[n] = a
		}
	case cTenta:
		return x.tentar(k, e)
	case cLanca:
		if k.e == nil {
			falha(c.l, "", "erro lançado pelo programa")
		}
		v := x.val(k.e, e, c.l)
		if r, ok := v.(*Erro); ok {
			panic(&Erro{Msg: r.Msg, Dica: r.Dica, Linha: c.l, Valor: r.Valor})
		}
		panic(&Erro{Msg: x.texto(v, c.l), Linha: c.l, Valor: v})
	case cAfirma:
		if !x.verd(x.val(k.c, e, c.l), c.l) {
			m := "a verificação do assert falhou"
			if k.m != nil {
				m = x.texto(x.val(k.m, e, c.l), c.l)
			}
			falha(c.l, "", "%s", m)
		}
	case cDel:
		switch a := k.e.(type) {
		case eNome:
			if _, ok := e.v[a.n]; !ok {
				falha(c.l, "", "%q não existe", a.n)
			}
			delete(e.v, a.n)
		case eIndice:
			o, i := x.val(a.o, e, c.l), x.val(a.i, e, c.l)
			switch q := o.(type) {
			case *PyObj:
				defer na(c.l)
				x.pedePy("tiraitem", q, i)
			case *Dict:
				if _, ok := q.Tira(i); !ok {
					falha(c.l, "", "a chave %s não existe", repr(i))
				}
			case *Lista:
				p := x.posicao(i, len(q.I), c.l)
				q.I = append(q.I[:p], q.I[p+1:]...)
			default:
				falha(c.l, "", "não dá para apagar item de %s", tipoDe(o))
			}
		default:
			falha(c.l, "", "o del apaga um nome ou um item: del lista[0]")
		}
	}
	return ctlNada
}

func (x *Motor) tentar(k cTenta, e *escopo) (r ctl) {
	if k.fim != nil {
		defer func() {
			q := recover()
			if q == any(ErroParado) {
				panic(q)
			}
			if f := x.bloco(k.fim, e); f != ctlNada {
				r = f
				return
			}
			if q != nil {
				panic(q)
			}
		}()
	}
	if !k.temErro {
		return x.bloco(k.corpo, e)
	}
	fundo := x.fundo
	var er *Erro
	r = func() (r ctl) {
		defer func() {
			if q := recover(); q != nil {
				if z, ok := q.(*Erro); ok {
					er = z
					return
				}
				panic(q)
			}
		}()
		return x.bloco(k.corpo, e)
	}()
	if er == nil {
		return r
	}
	x.fundo = fundo
	if k.nome != "" {
		e.v[k.nome] = er
	}
	return x.bloco(k.erro, e)
}

func (x *Motor) vars(e *escopo) [][2]string {
	r := [][2]string{}
	for q := e; q != nil; q = q.pai {
		for _, n := range ordemNomes(q.v) {
			v := q.v[n]
			switch v.(type) {
			case *Funcao, *Embutida, *Classe, *Modulo:
				continue
			}
			s := repr(v)
			if utf8.RuneCountInString(s) > 120 {
				s = string([]rune(s)[:120]) + "..."
			}
			r = append(r, [2]string{n, s})
		}
		if q.pai == nil && q != q.glob {
			break
		}
	}
	return r
}

// deFora diz se o valor veio de outro arquivo ou do Python e pode ser chamado.
func deFora(v any) bool {
	switch q := v.(type) {
	case *Metodo:
		return true
	case *PyObj:
		return q.chamar
	}
	return false
}

func (x *Motor) verd(v any, l int) bool {
	if o, ok := v.(*PyObj); ok {
		defer na(l)
		return x.pedePy("bool", o) == true
	}
	if o, ok := v.(*Objeto); ok {
		if f, c := o.C.busca("__len__"); f != nil {
			return verdade(x.chamar(&Metodo{o, f, c}, nil, nil, l))
		}
	}
	return verdade(v)
}
func (x *Motor) texto(v any, l int) string {
	switch o := v.(type) {
	case *Objeto:
		if f, c := o.C.busca("__str__"); f != nil {
			return Texto(x.chamar(&Metodo{o, f, c}, nil, nil, l))
		}
	case *Erro:
		return o.Msg
	case *PyObj:
		defer na(l)
		return Texto(x.pedePy("texto", o))
	}
	return Texto(v)
}

/* ---------- guardar valores ---------- */

func (x *Motor) guardar(a expr, v any, e *escopo, l int) {
	switch k := a.(type) {
	case eNome:
		if f, ok := e.fora[k.n]; ok {
			f.v[k.n] = v
			return
		}
		e.v[k.n] = v
	case eAttr:
		o := x.val(k.o, e, l)
		switch q := o.(type) {
		case *Objeto:
			if _, ok := q.A[k.n]; !ok {
				q.o = append(q.o, k.n)
			}
			q.A[k.n] = v
		case *Classe:
			q.Attrs[k.n] = v
		case *PyObj:
			defer na(l)
			x.pedePy("poeattr", q, k.n, v)
		case *Modulo:
			q.A[k.n] = v
		default:
			falha(l, "", "não dá para criar .%s em %s", k.n, tipoDe(o))
		}
	case eIndice:
		o, i := x.val(k.o, e, l), x.val(k.i, e, l)
		switch q := o.(type) {
		case *Lista:
			q.I[x.posicao(i, len(q.I), l)] = v
		case *Dict:
			defer na(l)
			q.Põe(i, v)
		case *PyObj:
			defer na(l)
			x.pedePy("poeitem", q, i, v)
		case string, *Tupla:
			falha(l, "Crie um novo valor no lugar.", "%s não pode ser mudado por partes", tipoDe(o))
		default:
			falha(l, "", "%s não tem itens", tipoDe(o))
		}
	case eTupla:
		x.repartir(k.itens, v, e, l)
	case eLista:
		x.repartir(k.itens, v, e, l)
	}
}
func (x *Motor) repartir(as []expr, v any, e *escopo, l int) {
	is := x.itens(v, l)
	if len(is) != len(as) {
		falha(l, "", "são %d nomes para %d valores", len(as), len(is))
	}
	for i, a := range as {
		x.guardar(a, is[i], e, l)
	}
}
func (x *Motor) mais(k cMais, e *escopo, l int) {
	v := x.val(k.e, e, l)
	if n, ok := k.alvo.(eNome); ok {
		if _, tem := e.v[n.n]; !tem && e != e.glob && e.fora[n.n] == nil {
			if _, ok := e.glob.v[n.n]; ok {
				falha(l, "Escreva \"global "+n.n+"\" no começo da função.", "%q foi criado fora desta função", n.n)
			}
		}
	}
	a := x.val(k.alvo, e, l)
	if q, ok := a.(*Lista); ok && k.op == "+" {
		q.I = append(q.I, x.itens(v, l)...)
		return
	}
	x.guardar(k.alvo, x.conta(k.op, a, v, l), e, l)
}
func (x *Motor) posicao(i any, n, l int) int {
	p, ok := i.(int64)
	if !ok {
		if b, z := i.(bool); z && b {
			p, ok = 1, true
		} else if z {
			ok = true
		}
	}
	if !ok {
		falha(l, "", "a posição precisa ser um número inteiro, não %s", tipoDe(i))
	}
	q := p
	if q < 0 {
		q += int64(n)
	}
	if q < 0 || q >= int64(n) {
		if n == 0 {
			falha(l, "", "a lista está vazia: não existe a posição %d", p)
		}
		falha(l, fmt.Sprintf("As posições vão de 0 até %d.", n-1), "não existe a posição %d: são só %d itens", p, n)
	}
	return int(q)
}

/* ---------- percorrer ---------- */

type faixa struct{ a, b, p int64 }

func (r faixa) n() int64 {
	if r.p > 0 && r.a < r.b {
		return (r.b-r.a-1)/r.p + 1
	}
	if r.p < 0 && r.a > r.b {
		return (r.a-r.b-1)/(-r.p) + 1
	}
	return 0
}
func (x *Motor) percorrer(v any, l int, f func(any) bool) {
	switch q := v.(type) {
	case faixa:
		for i, n := q.a, q.n(); n > 0; n-- {
			if !f(i) {
				return
			}
			i += q.p
		}
	case *Lista:
		for i := 0; i < len(q.I); i++ {
			if !f(q.I[i]) {
				return
			}
		}
	case *Tupla:
		for _, i := range q.I {
			if !f(i) {
				return
			}
		}
	case string:
		for _, c := range q {
			if !f(string(c)) {
				return
			}
		}
	case *PyObj:
		defer na(l)
		it := x.pedePy("iter", q)
		for {
			is := x.pedePy("prox", it).(*Lista).I
			for _, i := range is {
				if !f(i) {
					return
				}
			}
			if len(is) < 500 {
				return
			}
		}
	case *Dict:
		for _, k := range append([]any{}, q.ch...) {
			if !f(k) {
				return
			}
		}
	case int64:
		falha(l, "Use range: for i in range "+Texto(q)+" { ... }", "não dá para percorrer um número")
	default:
		falha(l, "", "não dá para percorrer %s", tipoDe(v))
	}
}
func (x *Motor) itens(v any, l int) []any {
	switch q := v.(type) {
	case *Lista:
		return q.I
	case *Tupla:
		return q.I
	case faixa:
		if q.n() > 20e6 {
			falha(l, "", "são itens demais")
		}
	}
	r := []any{}
	x.percorrer(v, l, func(i any) bool { r = append(r, i); return true })
	return r
}

/* ---------- valores ---------- */

func (x *Motor) nome(n string, e *escopo) (any, bool) {
	if f, ok := e.fora[n]; ok {
		v, ok := f.v[n]
		return v, ok
	}
	for q := e; q != nil; q = q.pai {
		if v, ok := q.v[n]; ok {
			return v, true
		}
	}
	if v, ok := e.glob.v[n]; ok {
		return v, true
	}
	if f, ok := embutidos[n]; ok {
		return f, true
	}
	return nil, false
}

func (x *Motor) soltar(ex expr, e *escopo, l int) {
	v := x.val(ex, e, l)
	switch ex.(type) {
	case eNome:
		if f, ok := v.(*Funcao); ok && !precisa(f) {
			x.chamar(f, nil, nil, l)
		} else if b, ok := v.(*Embutida); ok && b.min == 0 {
			x.chamar(b, nil, nil, l)
		}
	}
}
func precisa(f *Funcao) bool {
	for _, p := range f.def.ps {
		if p.padrao == nil && !p.resto {
			return true
		}
	}
	return false
}

func (x *Motor) val(ex expr, e *escopo, l int) any {
	switch k := ex.(type) {
	case eValor:
		return k.v
	case eNome:
		if v, ok := e.v[k.n]; ok {
			return v
		}
		v, ok := x.nome(k.n, e)
		if !ok {
			if k.n == "super" {
				return x.super(e, k.l)
			}
			d := parecido(k.n, x, e)
			if d != "" {
				d = "Você quis dizer " + d + "?"
			}
			falha(k.l, d, "não conheço o nome %q", k.n)
		}
		return v
	case eAttr:
		v := x.attr(x.val(k.o, e, l), k.n, k.l)
		// método sem parâmetros roda sozinho: print pessoa.saudacao
		if m, ok := v.(*Metodo); ok {
			if f, ok := m.f.(*Funcao); ok && len(f.def.ps) == 0 {
				return x.chamar(m, nil, nil, k.l)
			}
			if b, ok := m.f.(*Embutida); ok && b.min == 0 {
				return x.chamar(m, nil, nil, k.l)
			}
		}
		if b, ok := v.(*Embutida); ok && b.max == 0 {
			return x.chamar(b, nil, nil, k.l)
		}
		return v
	case eChama:
		return x.chamada(k, e)
	case eBin:
		a := x.val(k.a, e, k.l)
		b := x.val(k.b, e, k.l)
		return x.conta(k.op, a, b, k.l)
	case eComp:
		a := x.val(k.es[0], e, k.l)
		for i, op := range k.ops {
			b := x.val(k.es[i+1], e, k.l)
			if len(k.ops) == 1 {
				if v, ok := x.comparaPy(op, a, b, k.l); ok {
					return v
				}
			}
			if !x.compara(op, a, b, k.l) {
				return false
			}
			a = b
		}
		return true
	case eE:
		if a := x.val(k.a, e, l); !x.verd(a, l) {
			return a
		}
		return x.val(k.b, e, l)
	case eOu:
		if a := x.val(k.a, e, l); x.verd(a, l) {
			return a
		}
		return x.val(k.b, e, l)
	case eUn:
		a := x.val(k.a, e, k.l)
		if k.op == "not" {
			return !x.verd(a, k.l)
		}
		if o, ok := a.(*PyObj); ok && k.op == "-" {
			defer na(k.l)
			return x.pedePy("neg", o)
		}
		if _, ok := numero(a); !ok {
			falha(k.l, "", "o sinal %s precisa de um número, não de %s", k.op, tipoDe(a))
		}
		if k.op == "-" {
			return x.conta("-", int64(0), a, k.l)
		}
		return a
	case eSe:
		if x.verd(x.val(k.c, e, l), l) {
			return x.val(k.a, e, l)
		}
		return x.val(k.b, e, l)
	case eTextoF:
		var b strings.Builder
		for _, p := range k.partes {
			if q, ok := p.(eParte); ok {
				v := x.val(q.e, e, k.l)
				if q.fmt != "" {
					b.WriteString(formatar(v, q.fmt, k.l))
				} else {
					b.WriteString(x.texto(v, k.l))
				}
			} else {
				b.WriteString(p.(eValor).v.(string))
			}
		}
		return b.String()
	case eLista:
		r := make([]any, len(k.itens))
		for i, a := range k.itens {
			r[i] = x.val(a, e, l)
		}
		return &Lista{r}
	case eTupla:
		r := make([]any, len(k.itens))
		for i, a := range k.itens {
			r[i] = x.val(a, e, l)
		}
		return &Tupla{r}
	case eDict:
		defer na(k.l)
		d := NovoDict()
		for i := range k.ch {
			d.Põe(x.val(k.ch[i], e, k.l), x.val(k.va[i], e, k.l))
		}
		return d
	case eCompr:
		q := &escopo{v: map[string]any{}, pai: e, glob: e.glob, nome: e.nome, fora: e.fora}
		var li []any
		d := NovoDict()
		x.percorrer(x.val(k.em, e, k.l), k.l, func(v any) bool {
			x.confere()
			x.guardar(k.alvo, v, q, k.l)
			if k.se != nil && !x.verd(x.val(k.se, q, k.l), k.l) {
				return true
			}
			if k.dict {
				d.Põe(x.val(k.k, q, k.l), x.val(k.e, q, k.l))
			} else {
				li = append(li, x.val(k.e, q, k.l))
			}
			return true
		})
		if k.dict {
			return d
		}
		return &Lista{li}
	case eIndice:
		return x.item(x.val(k.o, e, k.l), x.val(k.i, e, k.l), k.l)
	case eFatia:
		return x.fatia(k, e)
	case eLambda:
		return x.criar(k.f, e, k.f.l)
	}
	panic(fmt.Sprintf("expressão %T", ex))
}

func (x *Motor) item(o, i any, l int) any {
	switch q := o.(type) {
	case *Lista:
		return q.I[x.posicao(i, len(q.I), l)]
	case *Tupla:
		return q.I[x.posicao(i, len(q.I), l)]
	case string:
		r := []rune(q)
		return string(r[x.posicao(i, len(r), l)])
	case *Dict:
		defer na(l)
		v, ok := q.Pega(i)
		if !ok {
			d := "O dicionário está vazio."
			if len(q.ch) > 0 {
				s := []string{}
				for _, k := range q.ch[:min(8, len(q.ch))] {
					s = append(s, repr(k))
				}
				d = "As chaves são: " + strings.Join(s, ", ") + "."
			}
			falha(l, d, "a chave %s não existe", repr(i))
		}
		return v
	case faixa:
		p := x.posicao(i, int(q.n()), l)
		return q.a + int64(p)*q.p
	case *PyObj:
		defer na(l)
		return x.pedePy("item", q, i)
	case *Objeto:
		if f, c := q.C.busca("__getitem__"); f != nil {
			return x.chamar(&Metodo{q, f, c}, []any{i}, nil, l)
		}
	}
	falha(l, "", "%s não tem itens com [ ]", tipoDe(o))
	return nil
}
func (x *Motor) fatia(k eFatia, e *escopo) any {
	o := x.val(k.o, e, k.l)
	var is []any
	var rs []rune
	n := 0
	switch q := o.(type) {
	case *PyObj:
		defer na(k.l)
		v := func(a expr) any {
			if a == nil {
				return nil
			}
			return x.val(a, e, k.l)
		}
		return x.pedePy("fatia", q, v(k.a), v(k.b), v(k.p))
	case string:
		rs = []rune(q)
		n = len(rs)
	case *Lista, *Tupla, faixa:
		is = x.itens(q, k.l)
		n = len(is)
	default:
		falha(k.l, "", "não dá para fatiar %s", tipoDe(o))
	}
	num := func(a expr, d int) int {
		if a == nil {
			return d
		}
		v := x.val(a, e, k.l)
		if v == nil {
			return d
		}
		i, ok := v.(int64)
		if !ok {
			falha(k.l, "", "a fatia precisa de números inteiros")
		}
		return int(max(min(i, 1<<40), -1<<40))
	}
	p := num(k.p, 1)
	if p == 0 {
		falha(k.l, "", "o passo da fatia não pode ser zero")
	}
	da, db := 0, n
	if p < 0 {
		da, db = n-1, -n-1
	}
	aj := func(i int) int {
		if i < 0 {
			i += n
		}
		if p > 0 {
			return max(0, min(i, n))
		}
		return max(-1, min(i, n-1))
	}
	a, b := aj(num(k.a, da)), aj(num(k.b, db))
	var ix []int
	for i := a; (p > 0 && i < b) || (p < 0 && i > b); i += p {
		ix = append(ix, i)
	}
	if rs != nil || is == nil {
		r := make([]rune, len(ix))
		for i, j := range ix {
			r[i] = rs[j]
		}
		return string(r)
	}
	r := make([]any, len(ix))
	for i, j := range ix {
		r[i] = is[j]
	}
	if _, ok := o.(*Tupla); ok {
		return &Tupla{r}
	}
	return &Lista{r}
}

func (x *Motor) compara(op string, a, b any, l int) bool {
	if v, ok := x.comparaPy(op, a, b, l); ok {
		return x.verd(v, l)
	}
	switch op {
	case "==", "!=":
		r := false
		if o, ok := a.(*Objeto); ok {
			if f, c := o.C.busca("__eq__"); f != nil {
				r = verdade(x.chamar(&Metodo{o, f, c}, []any{b}, nil, l))
				return r == (op == "==")
			}
		}
		r = igual(a, b)
		return r == (op == "==")
	case "is":
		return igual(a, b) && tipoDe(a) == tipoDe(b)
	case "is not":
		return !(igual(a, b) && tipoDe(a) == tipoDe(b))
	case "in":
		return x.contem(b, a, l)
	case "not in":
		return !x.contem(b, a, l)
	case "<":
		return x.menorQue(a, b, l)
	case ">":
		return x.menorQue(b, a, l)
	case "<=":
		return comparar(a, b, l) <= 0
	}
	return comparar(a, b, l) >= 0
}

// comparaPy deixa o Python comparar o que é dele. Uma tabela comparada devolve outra tabela.
func (x *Motor) comparaPy(op string, a, b any, l int) (any, bool) {
	_, p := a.(*PyObj)
	_, q := b.(*PyObj)
	if !p && !q {
		return nil, false
	}
	defer na(l)
	switch op {
	case "in":
		if !q {
			return nil, false
		}
		return x.pedePy("contem", b, a), true
	case "not in":
		if !q {
			return nil, false
		}
		return x.pedePy("contem", b, a) != true, true
	case "is", "is not":
		if a == nil || b == nil {
			return (a == b) == (op == "is"), true
		}
		op = map[string]string{"is": "==", "is not": "!="}[op]
	}
	if (op == "==" || op == "!=") && (a == nil || b == nil) {
		return op == "!=", true
	}
	return x.pedePy(op, a, b), true
}

func (x *Motor) contem(o, v any, l int) bool {
	switch q := o.(type) {
	case string:
		s, ok := v.(string)
		if !ok {
			falha(l, "", "para procurar num texto, use outro texto")
		}
		return strings.Contains(q, s)
	case *Dict:
		defer na(l)
		_, ok := q.Pega(v)
		return ok
	}
	r := false
	x.percorrer(o, l, func(i any) bool { r = igual(i, v); return !r })
	return r
}

/* ---------- funções e classes ---------- */

func (x *Motor) criar(d *defFunc, e *escopo, l int) *Funcao {
	f := &Funcao{def: d, env: e}
	for _, p := range d.ps {
		if p.padrao != nil {
			f.padrao = append(f.padrao, x.val(p.padrao, e, l))
		} else {
			f.padrao = append(f.padrao, nil)
		}
	}
	return f
}

func (x *Motor) chamada(k eChama, e *escopo) any {
	var f any
	if a, ok := k.f.(eAttr); ok {
		f = x.attr(x.val(a.o, e, k.l), a.n, a.l)
	} else {
		f = x.val(k.f, e, k.l)
	}
	args := make([]any, 0, len(k.args))
	for _, a := range k.args {
		if s, ok := a.(eEspalha); ok {
			args = append(args, x.itens(x.val(s.e, e, k.l), k.l)...)
		} else {
			args = append(args, x.val(a, e, k.l))
		}
	}
	var kw map[string]any
	if len(k.kn) > 0 {
		kw = map[string]any{}
		for i, n := range k.kn {
			kw[n] = x.val(k.kv[i], e, k.l)
		}
	}
	return x.chamar(f, args, kw, k.l)
}

func (x *Motor) chamar(f any, a []any, kw map[string]any, l int) any {
	switch q := f.(type) {
	case *Funcao:
		return x.funcao(q, a, kw, nil, nil, l)
	case *Metodo:
		if b, ok := q.f.(*Embutida); ok {
			return x.embutida(b, append([]any{q.self}, a...), kw, l, 1)
		}
		return x.funcao(q.f.(*Funcao), a, kw, q.self, q.c, l)
	case *Embutida:
		return x.embutida(q, a, kw, l, 0)
	case *Classe:
		o := &Objeto{C: q, A: map[string]any{}}
		if i, c := q.busca("__init__"); i != nil {
			x.funcao(i.(*Funcao), a, kw, o, c, l)
		} else if len(a) > 0 {
			falha(l, "Crie o método __init__ na classe para receber valores.", "a classe %s não recebe valores", q.Nome)
		}
		return o
	case super:
		return q
	case *Modelo:
		return x.prever(q, a, l)
	case *PyObj:
		defer na(l)
		var k any
		if len(kw) > 0 {
			k = kw
		}
		return x.pedePy("chama", q, &Lista{a}, k)
	case *Objeto:
		if i, c := q.C.busca("__call__"); i != nil {
			return x.chamar(&Metodo{q, i, c}, a, kw, l)
		}
	}
	falha(l, "", "%s não é função, então não dá para chamar", tipoDe(f))
	return nil
}
func (x *Motor) embutida(b *Embutida, a []any, kw map[string]any, l, m int) any {
	n := len(a) - m
	if n < b.min || (b.max >= 0 && n > b.max) {
		q := fmt.Sprint(b.min)
		if b.max < 0 {
			q = "pelo menos " + q
		} else if b.max != b.min {
			q = fmt.Sprintf("de %d a %d", b.min, b.max)
		}
		falha(l, "", "%s recebe %s valor(es), mas vieram %d", b.nome, q, n)
	}
	defer na(l)
	return b.f(x, a, kw)
}
func (x *Motor) funcao(f *Funcao, a []any, kw map[string]any, self any, c *Classe, l int) any {
	d := f.def
	x.fundo++
	if x.fundo > limiteFundo {
		falha(l, "A função está chamando ela mesma sem parar? Confira a condição de saída.", "a função %s se chamou vezes demais", d.nome)
	}
	defer func() { x.fundo-- }()
	e := &escopo{v: make(map[string]any, len(d.ps)+3), glob: f.env.glob, nome: d.nome}
	if f.env != f.env.glob {
		e.pai = f.env
	}
	if self != nil {
		e.v["self"] = self
		e.v["__classe__"] = c
	}
	i := 0
	for j, p := range d.ps {
		if p.resto {
			e.v[p.n] = &Lista{append([]any{}, a[min(i, len(a)):]...)}
			i = len(a)
			continue
		}
		if v, ok := kw[p.n]; ok {
			e.v[p.n] = v
			continue
		}
		if i < len(a) {
			e.v[p.n] = a[i]
			i++
		} else if p.padrao != nil {
			e.v[p.n] = f.padrao[j]
		} else {
			falha(l, "", "faltou o valor de %q ao chamar %s", p.n, d.nome)
		}
	}
	if i < len(a) {
		falha(l, "", "%s recebe %d valor(es), mas vieram %d", d.nome, len(d.ps), len(a))
	}
	for n := range kw {
		ok := false
		for _, p := range d.ps {
			ok = ok || p.n == n
		}
		if !ok {
			falha(l, "", "%s não tem o parâmetro %q", d.nome, n)
		}
	}
	if d.exp != nil {
		return x.val(d.exp, e, d.l)
	}
	if x.bloco(d.corpo, e) == ctlVolta {
		return e.volta
	}
	return nil
}
func (x *Motor) classe(k cClasse, e *escopo, l int) {
	c := &Classe{Nome: k.nome, Attrs: map[string]any{}}
	if k.pai != nil {
		p, ok := x.val(k.pai, e, l).(*Classe)
		if !ok {
			falha(l, "", "a classe mãe de %s precisa ser uma classe", k.nome)
		}
		c.Pai = p
	}
	q := &escopo{v: map[string]any{}, pai: e, glob: e.glob, nome: k.nome}
	if e == e.glob {
		q.pai = nil
	}
	for i := range k.corpo {
		if f, ok := k.corpo[i].c.(cFunc); ok {
			c.Attrs[f.f.nome] = x.criar(f.f, e, k.corpo[i].l)
			continue
		}
		x.cmd(&k.corpo[i], q)
	}
	for n, v := range q.v {
		c.Attrs[n] = v
	}
	e.v[k.nome] = c
}
func (x *Motor) super(e *escopo, l int) any {
	for q := e; q != nil; q = q.pai {
		if c, ok := q.v["__classe__"].(*Classe); ok {
			if c.Pai == nil {
				falha(l, "", "a classe %s não tem classe mãe", c.Nome)
			}
			return super{q.v["self"].(*Objeto), c.Pai}
		}
	}
	falha(l, "", "super só funciona dentro de um método")
	return nil
}

func (x *Motor) attr(o any, n string, l int) any {
	switch q := o.(type) {
	case *Objeto:
		if v, ok := q.A[n]; ok {
			return v
		}
		if v, c := q.C.busca(n); v != nil {
			if f, ok := v.(*Funcao); ok {
				return &Metodo{q, f, c}
			}
			return v
		}
		d := ""
		if len(q.o) > 0 {
			d = "Ele tem: " + strings.Join(q.o, ", ") + "."
		}
		falha(l, d, "%s não tem %q", q.C.Nome, n)
	case super:
		if v, c := q.c.busca(n); v != nil {
			return &Metodo{q.o, v, c}
		}
		if n == "__init__" {
			return &Embutida{nome: n, max: -1, f: func(*Motor, []any, map[string]any) any { return nil }}
		}
		falha(l, "", "a classe mãe não tem %q", n)
	case *Classe:
		if v, _ := q.busca(n); v != nil {
			return v
		}
		falha(l, "", "a classe %s não tem %q", q.Nome, n)
	case *Modulo:
		if v, ok := q.A[n]; ok {
			return v
		}
		falha(l, "", "o módulo %s não tem %q", q.Nome, n)
	case *PyObj:
		defer na(l)
		return x.pedePy("attr", q, n)
	case *Modelo:
		if v, ok := q.attr(n); ok {
			return v
		}
	case *Erro:
		if n == "message" || n == "msg" {
			return q.Msg
		}
		if n == "line" {
			return int64(q.Linha)
		}
	case nil:
		falha(l, "A função que devolveu este valor tem return?", "o valor é None (vazio), então não tem .%s", n)
	}
	if m, ok := metodos[tipoDe(o)][n]; ok {
		return &Metodo{self: o, f: m}
	}
	falha(l, "", "%s não tem .%s", tipoDe(o), n)
	return nil
}

func (x *Motor) criarIA(k cIA, e *escopo, l int) (m *Modelo) {
	kw := map[string]any{"name": k.nome}
	var xs, ys []any
	for _, o := range k.ops {
		v := make([]any, len(o.args))
		for i, a := range o.args {
			v[i] = x.val(a, e, o.l)
		}
		if o.n == "learn" {
			if len(v) != 2 {
				falha(o.l, "O formato é: learn exemplos respostas", "o learn recebe duas listas: os exemplos e as respostas")
			}
			xs, ys = x.itens(v[0], o.l), x.itens(v[1], o.l)
			continue
		}
		if o.n == "layers" && len(v) > 1 {
			kw[o.n] = &Lista{v}
		} else if len(v) != 1 {
			falha(o.l, "", "%s recebe um valor só", o.n)
		} else {
			kw[o.n] = v[0]
		}
	}
	if xs == nil {
		falha(l, "Coloque dentro do bloco: learn exemplos respostas", "a IA %s não tem com o que aprender", k.nome)
	}
	defer na(l)
	return x.treinar(xs, ys, x.lerOpcoes(kw))
}

/* ---------- importar ---------- */

func (x *Motor) importar(k cImporta, e *escopo, l int) {
	if k.mod == "python" { // from python import numpy
		if k.nomes == nil {
			falha(l, "Escreva, por exemplo: import python.numpy as np", "diga qual biblioteca do Python você quer")
		}
		defer na(l)
		for i, q := range k.nomes {
			e.v[k.cs[i]] = x.pedePy("importa", q)
		}
		return
	}
	if n, ok := strings.CutPrefix(k.mod, "python/"); ok {
		defer na(l)
		n = strings.ReplaceAll(n, "/", ".")
		if k.nomes == nil {
			e.v[k.como] = x.pedePy("importa", n)
			return
		}
		for i, q := range k.nomes {
			if q == "*" {
				falha(l, "Diga os nomes, ou use: import python."+n, "com o Python não dá para importar tudo com *")
			}
			e.v[k.cs[i]] = x.pedePy("de", n, q)
		}
		return
	}
	m, ok := x.mods[k.mod]
	if !ok {
		if f, ok := modulos[k.mod]; ok {
			m = &Modulo{k.mod, f()}
		} else {
			m = x.modulo(k.mod, l)
		}
		x.mods[k.mod] = m
	}
	if k.nomes == nil {
		e.v[k.como] = m
		return
	}
	for i, n := range k.nomes {
		if n == "*" {
			for a, v := range m.A {
				e.v[a] = v
			}
			continue
		}
		v, ok := m.A[n]
		if !ok {
			falha(l, "", "o módulo %s não tem %q", m.Nome, n)
		}
		e.v[k.cs[i]] = v
	}
}
func (x *Motor) modulo(n string, l int) *Modulo {
	d := "Os módulos prontos são: " + strings.Join(ordemNomes(modulos), ", ") + ". Um módulo seu precisa estar na mesma pasta, com o nome " + n + ".aiba."
	if x.Amb.Abre == nil {
		falha(l, d, "não achei o módulo %q", n)
	}
	aqui := path.Dir(strings.ReplaceAll(x.arq, "\\", "/"))
	arq := path.Join(aqui, n+".aiba")
	b, err := x.Amb.Abre(arq)
	if errors.Is(err, os.ErrNotExist) { // pacote da pasta do projeto
		for _, d := range []string{path.Join(x.raiz, "pacotes", n), path.Join(aqui, "..", n)} {
			if errors.Is(err, os.ErrNotExist) && !strings.HasPrefix(d, "..") && !strings.Contains(n, "/") {
				arq = path.Join(d, n+".aiba")
				b, err = x.Amb.Abre(arq)
			}
		}
	}
	if errors.Is(err, os.ErrNotExist) && x.Amb.Pacote != nil {
		var q string
		if q, b, err = x.Amb.Pacote(n); err == nil {
			arq = q
		}
	}
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			falha(l, d+" Para instalar um pacote: aiba pacote instalar "+n, "não achei o módulo %q", n)
		}
		falha(l, "", "não consegui abrir %s.aiba: %v", n, err)
	}
	antes := x.arq
	x.arq = arq
	defer func() { x.arq = antes }()
	p, err := analisar(string(b))
	if err != nil {
		q := err.(*Erro)
		q.Arquivo = n + ".aiba"
		panic(q)
	}
	m := &Modulo{n, map[string]any{}}
	x.mods[n] = m
	g := &escopo{v: m.A}
	g.glob = g
	defer func() {
		if r := recover(); r != nil {
			if q, ok := r.(*Erro); ok && q.Arquivo == "" {
				q.Arquivo = n + ".aiba"
			}
			panic(r)
		}
	}()
	x.bloco(p, g)
	return m
}

func inteiro(v any, oque string) int {
	switch n := v.(type) {
	case int64:
		return int(n)
	case float64:
		if n == float64(int64(n)) {
			return int(n)
		}
	case bool:
		if n {
			return 1
		}
		return 0
	case *big.Int:
		falha(0, "", "%s é grande demais", oque)
	}
	falha(0, "", "%s precisa ser um número inteiro, não %s", oque, repr(v))
	return 0
}
