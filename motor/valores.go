package motor

import (
	"fmt"
	"math"
	"math/big"
	"sort"
	"strconv"
	"strings"
)

type (
	Lista struct{ I []any }
	Tupla struct{ I []any }
	Dict  struct {
		ch  []any
		va  []any
		pos map[any]int
	}
	Funcao struct {
		def    *defFunc
		env    *escopo
		padrao []any
	}
	Embutida struct {
		nome     string
		min, max int // max -1: quantos quiser
		f        func(x *Motor, a []any, kw map[string]any) any
	}
	Classe struct {
		Nome  string
		Pai   *Classe
		Attrs map[string]any
	}
	Objeto struct {
		C *Classe
		A map[string]any
		o []string
	}
	Metodo struct {
		self any
		f    any
		c    *Classe
	}
	Modulo struct {
		Nome string
		A    map[string]any
	}
	super struct {
		o *Objeto
		c *Classe
	}
)

func NovoDict() *Dict { return &Dict{pos: map[any]int{}} }

type chT string

func chave(v any) any {
	switch x := v.(type) {
	case nil:
		return chT("nil")
	case int64, string, bool:
		return x
	case float64:
		if x == math.Trunc(x) && math.Abs(x) < 1e15 {
			return int64(x)
		}
		return x
	case *big.Int:
		return chT("b" + x.String())
	case *Tupla:
		return chT(repr(x))
	case *Objeto, *Classe, *Funcao, *PyObj:
		return x
	}
	falha(0, "Use texto, número ou tupla como chave.", "%s não pode ser chave de dicionário", tipoDe(v))
	return nil
}
func (d *Dict) Pega(k any) (any, bool) {
	if i, ok := d.pos[chave(k)]; ok {
		return d.va[i], true
	}
	return nil, false
}
func (d *Dict) Põe(k, v any) {
	c := chave(k)
	if i, ok := d.pos[c]; ok {
		d.va[i] = v
		return
	}
	d.pos[c] = len(d.ch)
	d.ch = append(d.ch, k)
	d.va = append(d.va, v)
}
func (d *Dict) Tira(k any) (any, bool) {
	c := chave(k)
	i, ok := d.pos[c]
	if !ok {
		return nil, false
	}
	v := d.va[i]
	d.ch = append(append([]any{}, d.ch[:i]...), d.ch[i+1:]...)
	d.va = append(append([]any{}, d.va[:i]...), d.va[i+1:]...)
	delete(d.pos, c)
	for q, j := range d.pos {
		if j > i {
			d.pos[q] = j - 1
		}
	}
	return v, true
}

func tipoDe(v any) string {
	switch x := v.(type) {
	case nil:
		return "None"
	case bool:
		return "bool"
	case int64, *big.Int:
		return "int"
	case float64:
		return "float"
	case string:
		return "str"
	case *Lista:
		return "list"
	case *Tupla:
		return "tuple"
	case *Dict:
		return "dict"
	case *Funcao, *Embutida, *Metodo:
		return "function"
	case *Classe:
		return "class"
	case *Objeto:
		return x.C.Nome
	case *Modulo:
		return "module"
	case *PyObj:
		return x.tipo
	case *Modelo:
		return "ai_model"
	}
	return fmt.Sprintf("%T", v)
}

func verdade(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case int64:
		return x != 0
	case float64:
		return x != 0
	case string:
		return x != ""
	case *Lista:
		return len(x.I) > 0
	case *Tupla:
		return len(x.I) > 0
	case *Dict:
		return len(x.ch) > 0
	}
	return true
}

func textoFloat(f float64) string {
	switch {
	case math.IsInf(f, 1):
		return "inf"
	case math.IsInf(f, -1):
		return "-inf"
	case math.IsNaN(f):
		return "nan"
	}
	a := math.Abs(f)
	if a != 0 && (a >= 1e16 || a < 1e-4) {
		return strconv.FormatFloat(f, 'e', -1, 64)
	}
	s := strconv.FormatFloat(f, 'f', -1, 64)
	if !strings.Contains(s, ".") {
		s += ".0"
	}
	return s
}

func repr(v any) string {
	if s, ok := v.(string); ok {
		q := "'"
		if strings.Contains(s, "'") && !strings.Contains(s, `"`) {
			q = `"`
		}
		return q + strings.NewReplacer("\\", "\\\\", "\n", "\\n", "\t", "\\t", q, "\\"+q).Replace(s) + q
	}
	return textoN(v, 0)
}
func Texto(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return textoN(v, 0)
}
func textoN(v any, n int) string {
	if n > 20 {
		return "..."
	}
	junta := func(is []any) string {
		p := make([]string, len(is))
		for i, x := range is {
			if s, ok := x.(string); ok {
				p[i] = repr(s)
			} else {
				p[i] = textoN(x, n+1)
			}
		}
		return strings.Join(p, ", ")
	}
	switch x := v.(type) {
	case nil:
		return "None"
	case bool:
		if x {
			return "True"
		}
		return "False"
	case int64:
		return strconv.FormatInt(x, 10)
	case *big.Int:
		return x.String()
	case float64:
		return textoFloat(x)
	case string:
		return repr(x)
	case *Lista:
		return "[" + junta(x.I) + "]"
	case *Tupla:
		if len(x.I) == 1 {
			return "(" + junta(x.I) + ",)"
		}
		return "(" + junta(x.I) + ")"
	case *Dict:
		p := make([]string, len(x.ch))
		for i := range x.ch {
			p[i] = junta(x.ch[i:i+1]) + ": " + junta(x.va[i:i+1])
		}
		return "{" + strings.Join(p, ", ") + "}"
	case *Funcao:
		return "<função " + x.def.nome + ">"
	case *Embutida:
		return "<função " + x.nome + ">"
	case *Metodo:
		return "<método>"
	case *Classe:
		return "<classe " + x.Nome + ">"
	case *Objeto:
		return "<" + x.C.Nome + ">"
	case *Modulo:
		return "<módulo " + x.Nome + ">"
	case *PyObj:
		return "<" + x.tipo + " do Python>"
	case *Modelo:
		return x.resumo()
	}
	return fmt.Sprint(v)
}

func (c *Classe) busca(n string) (any, *Classe) {
	for k := c; k != nil; k = k.Pai {
		if v, ok := k.Attrs[n]; ok {
			return v, k
		}
	}
	return nil, nil
}

/* ---------- contas ---------- */

func numero(v any) (float64, bool) {
	switch x := v.(type) {
	case int64:
		return float64(x), true
	case float64:
		return x, true
	case bool:
		if x {
			return 1, true
		}
		return 0, true
	case *big.Int:
		f, _ := new(big.Float).SetInt(x).Float64()
		return f, true
	}
	return 0, false
}
func grande(v any) *big.Int {
	switch x := v.(type) {
	case int64:
		return big.NewInt(x)
	case bool:
		if x {
			return big.NewInt(1)
		}
		return new(big.Int)
	case *big.Int:
		return x
	}
	return nil
}
func menor(b *big.Int) any {
	if b.IsInt64() {
		return b.Int64()
	}
	return b
}

func igual(a, b any) bool {
	if x, ok := numero(a); ok {
		y, ok := numero(b)
		if !ok {
			return false
		}
		if p, q := grande(a), grande(b); p != nil && q != nil {
			return p.Cmp(q) == 0
		}
		return x == y
	}
	seq := func(p, q []any) bool {
		if len(p) != len(q) {
			return false
		}
		for i := range p {
			if !igual(p[i], q[i]) {
				return false
			}
		}
		return true
	}
	switch x := a.(type) {
	case *Lista:
		y, ok := b.(*Lista)
		return ok && seq(x.I, y.I)
	case *Tupla:
		y, ok := b.(*Tupla)
		return ok && seq(x.I, y.I)
	case *Dict:
		y, ok := b.(*Dict)
		if !ok || len(x.ch) != len(y.ch) {
			return false
		}
		for i, k := range x.ch {
			if v, ok := y.Pega(k); !ok || !igual(v, x.va[i]) {
				return false
			}
		}
		return true
	}
	return a == b
}

func comparar(a, b any, l int) int {
	if x, ok := numero(a); ok {
		if y, ok := numero(b); ok {
			if p, q := grande(a), grande(b); p != nil && q != nil {
				return p.Cmp(q)
			}
			switch {
			case x < y:
				return -1
			case x > y:
				return 1
			}
			return 0
		}
	}
	if x, ok := a.(string); ok {
		if y, ok := b.(string); ok {
			return strings.Compare(x, y)
		}
	}
	itens := func(v any) []any {
		switch x := v.(type) {
		case *Lista:
			return x.I
		case *Tupla:
			return x.I
		}
		return nil
	}
	if p, q := itens(a), itens(b); p != nil && q != nil {
		for i := 0; i < len(p) && i < len(q); i++ {
			if c := comparar(p[i], q[i], l); c != 0 {
				return c
			}
		}
		return len(p) - len(q)
	}
	d := ""
	if _, ok := a.(string); ok {
		d = "O input devolve texto. Para comparar números, use int(...) ou float(...)."
	} else if _, ok := b.(string); ok {
		d = "O input devolve texto. Para comparar números, use int(...) ou float(...)."
	}
	falha(l, d, "não dá para comparar %s com %s", tipoDe(a), tipoDe(b))
	return 0
}

func (x *Motor) conta(op string, a, b any, l int) any {
	if _, ok := a.(*PyObj); ok {
		defer na(l)
		return x.pedePy(op, a, b)
	}
	if _, ok := b.(*PyObj); ok {
		defer na(l)
		return x.pedePy(op, a, b)
	}
	if o, ok := a.(*Objeto); ok {
		if n := map[string]string{"+": "__add__", "-": "__sub__", "*": "__mul__", "/": "__truediv__"}[op]; n != "" {
			if f, c := o.C.busca(n); f != nil {
				return x.chamar(&Metodo{o, f, c}, []any{b}, nil, l)
			}
		}
	}
	p, pi := a.(int64)
	q, qi := b.(int64)
	if pi && qi {
		switch op {
		case "+":
			if r := p + q; (r > p) == (q > 0) {
				return r
			}
		case "-":
			if r := p - q; (r < p) == (q > 0) {
				return r
			}
		case "*":
			if p == 0 || q == 0 {
				return int64(0)
			}
			if r := p * q; r/q == p && !(p == -1 && q == math.MinInt64) && !(q == -1 && p == math.MinInt64) {
				return r
			}
		}
	}
	if m, n := grande(a), grande(b); m != nil && n != nil {
		r := new(big.Int)
		switch op {
		case "+":
			return menor(r.Add(m, n))
		case "-":
			return menor(r.Sub(m, n))
		case "*":
			return menor(r.Mul(m, n))
		case "//", "%":
			if n.Sign() == 0 {
				falha(l, "", "não existe divisão por zero")
			}
			q, s := new(big.Int), new(big.Int)
			q.QuoRem(m, n, s)
			if s.Sign() != 0 && (s.Sign() < 0) != (n.Sign() < 0) {
				q.Sub(q, big.NewInt(1))
				s.Add(s, n)
			}
			if op == "%" {
				return menor(s)
			}
			return menor(q)
		case "**":
			if n.Sign() >= 0 {
				if !n.IsInt64() || (m.BitLen() > 1 && n.Int64()*int64(m.BitLen()) > 4000000) {
					falha(l, "", "esta potência é grande demais")
				}
				return menor(r.Exp(m, n, nil))
			}
		}
	}
	if m, ok := numero(a); ok {
		if n, ok := numero(b); ok {
			if n == 0 && (op == "/" || op == "//" || op == "%") {
				falha(l, "Confira o valor de baixo antes de dividir.", "não existe divisão por zero")
			}
			switch op {
			case "+":
				return m + n
			case "-":
				return m - n
			case "*":
				return m * n
			case "/":
				return m / n
			case "//":
				return math.Floor(m / n)
			case "%":
				r := math.Mod(m, n)
				if r != 0 && (r < 0) != (n < 0) {
					r += n
				}
				return r
			case "**":
				return math.Pow(m, n)
			}
		}
	}
	switch op {
	case "+":
		switch s := a.(type) {
		case string:
			if t, ok := b.(string); ok {
				return s + t
			}
			falha(l, "Transforme em texto com str(...), ou use f\"texto {valor}\".", "não dá para juntar texto com %s", tipoDe(b))
		case *Lista:
			if t, ok := b.(*Lista); ok {
				return &Lista{append(append(make([]any, 0, len(s.I)+len(t.I)), s.I...), t.I...)}
			}
		case *Tupla:
			if t, ok := b.(*Tupla); ok {
				return &Tupla{append(append([]any{}, s.I...), t.I...)}
			}
		}
		if _, ok := b.(string); ok {
			falha(l, "Transforme em texto com str(...), ou em número com int(...).", "não dá para somar %s com texto", tipoDe(a))
		}
	case "*":
		if _, ok := a.(int64); ok {
			a, b = b, a
		}
		if n, ok := b.(int64); ok {
			n = max(n, 0)
			switch s := a.(type) {
			case string:
				if int64(len(s))*n > 50e6 {
					falha(l, "", "este texto ficaria grande demais")
				}
				return strings.Repeat(s, int(n))
			case *Lista:
				if int64(len(s.I))*n > 20e6 {
					falha(l, "", "esta lista ficaria grande demais")
				}
				r := make([]any, 0, len(s.I)*int(n))
				for ; n > 0; n-- {
					r = append(r, s.I...)
				}
				return &Lista{r}
			}
		}
	case "%":
		if _, ok := a.(string); ok {
			falha(l, "Use f\"Olá, {nome}\".", "a Aiba não usa %% para montar texto")
		}
	}
	nomes := map[string]string{"+": "somar", "-": "subtrair", "*": "multiplicar", "/": "dividir", "//": "dividir", "%": "calcular o resto de", "**": "elevar"}
	falha(l, "", "não dá para %s %s com %s", nomes[op], tipoDe(a), tipoDe(b))
	return nil
}

func ordenar(x *Motor, is []any, ch any, inv bool, l int) []any {
	type par struct{ k, v any }
	ps := make([]par, len(is))
	for i, v := range is {
		k := v
		if ch != nil {
			k = x.chamar(ch, []any{v}, nil, l)
		}
		ps[i] = par{k, v}
	}
	sort.SliceStable(ps, func(i, j int) bool {
		if inv {
			return x.menorQue(ps[j].k, ps[i].k, l)
		}
		return x.menorQue(ps[i].k, ps[j].k, l)
	})
	r := make([]any, len(ps))
	for i := range ps {
		r[i] = ps[i].v
	}
	return r
}
func (x *Motor) menorQue(a, b any, l int) bool {
	if o, ok := a.(*Objeto); ok {
		if f, c := o.C.busca("__lt__"); f != nil {
			return verdade(x.chamar(&Metodo{o, f, c}, []any{b}, nil, l))
		}
	}
	return comparar(a, b, l) < 0
}
