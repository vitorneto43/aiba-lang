package motor

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"math/rand"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

var embutidos map[string]*Embutida
var metodos map[string]map[string]*Embutida
var metodosComArg = map[string]bool{}
var modulos map[string]func() map[string]any

type fEmb = func(x *Motor, a []any, kw map[string]any) any

func ordemNomes[V any](m map[string]V) []string {
	r := make([]string, 0, len(m))
	for n := range m {
		if !strings.HasPrefix(n, "__") {
			r = append(r, n)
		}
	}
	sort.Strings(r)
	return r
}

func txt(v any, oque string) string {
	s, ok := v.(string)
	if !ok {
		falha(0, "Texto fica entre aspas. Para transformar em texto, use str(...).", "%s precisa ser texto, não %s", oque, tipoDe(v))
	}
	return s
}
func numf(v any, oque string) float64 {
	f, ok := numero(v)
	if !ok {
		falha(0, "", "%s precisa ser número, não %s", oque, repr(v))
	}
	return f
}
func opc(a []any, i int, kw map[string]any, n string, d any) any {
	if v, ok := kw[n]; ok {
		return v
	}
	if i < len(a) {
		return a[i]
	}
	return d
}
func (x *Motor) ler(n string) []byte {
	if x.Amb.Abre == nil {
		falha(0, "", "aqui não dá para abrir arquivos")
	}
	b, err := x.Amb.Abre(n)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			falha(0, "O arquivo precisa estar na mesma pasta do programa.", "não achei o arquivo %q", n)
		}
		falha(0, "", "não consegui abrir %q: %v", n, err)
	}
	return b
}
func (x *Motor) gravar(n string, b []byte) {
	if x.Amb.Grava == nil {
		falha(0, "", "aqui não dá para gravar arquivos")
	}
	if err := x.Amb.Grava(n, b); err != nil {
		falha(0, "", "não consegui gravar %q: %v", n, err)
	}
}

var reNum = regexp.MustCompile(`^[+-]?(\d+(\.\d*)?|\.\d+)([eE][+-]?\d+)?$`)

func paraInt(v any) any {
	switch n := v.(type) {
	case int64, *big.Int:
		return n
	case bool:
		return int64(inteiro(n, ""))
	case float64:
		if math.IsNaN(n) || math.IsInf(n, 0) {
			falha(0, "", "%s não vira inteiro", textoFloat(n))
		}
		b, _ := new(big.Float).SetFloat64(math.Trunc(n)).Int(nil)
		return menor(b)
	case string:
		b, ok := new(big.Int).SetString(strings.ReplaceAll(strings.TrimSpace(n), "_", ""), 10)
		if !ok {
			d := "Digite só números, sem letras."
			if reNum.MatchString(strings.Replace(strings.TrimSpace(n), ",", ".", 1)) {
				d = "Para números com casas decimais, use float(...)."
			}
			falha(0, d, "o texto %s não é um número inteiro", repr(n))
		}
		return menor(b)
	}
	falha(0, "", "não dá para transformar %s em inteiro", tipoDe(v))
	return nil
}
func paraFloat(v any) any {
	if f, ok := numero(v); ok {
		return f
	}
	if s, ok := v.(string); ok {
		s = strings.TrimSpace(s)
		// aceita a vírgula do Brasil: 3,5
		if strings.Count(s, ",") == 1 && !strings.Contains(s, ".") {
			s = strings.Replace(s, ",", ".", 1)
		}
		if reNum.MatchString(s) {
			f, _ := strconv.ParseFloat(s, 64)
			return f
		}
		falha(0, "", "o texto %s não é um número", repr(v))
	}
	falha(0, "", "não dá para transformar %s em número", tipoDe(v))
	return nil
}

var reFmt = regexp.MustCompile(`^([<>^]?)(0?)(\d*)(,?)(?:\.(\d+))?([fd%s]?)$`)

func formatar(v any, f string, l int) string {
	m := reFmt.FindStringSubmatch(f)
	if m == nil {
		falha(l, "Exemplos: {preco:.2f}  {nome:>10}  {total:,.2f}", "não entendi o formato %q", f)
	}
	larg, _ := strconv.Atoi(m[3])
	if larg > 10000 {
		falha(l, "", "largura grande demais")
	}
	s := ""
	n, ok := numero(v)
	if (m[6] == "f" || m[6] == "%" || m[5] != "") && m[6] != "s" && ok {
		c := 6
		if m[5] != "" {
			c, _ = strconv.Atoi(m[5])
		}
		if m[6] == "%" {
			n *= 100
		}
		s = strconv.FormatFloat(n, 'f', min(c, 60), 64)
	} else {
		if (m[6] == "f" || m[6] == "%" || m[6] == "d") && !ok {
			falha(l, "", "o formato %q precisa de um número, não de %s", f, tipoDe(v))
		}
		s = Texto(v)
	}
	if m[4] != "" {
		i := strings.IndexByte(s, '.')
		if i < 0 {
			i = len(s)
		}
		for k := i - 3; k > 0 && s[k-1] != '-'; k -= 3 {
			s = s[:k] + "," + s[k:]
		}
	}
	if m[6] == "%" {
		s += "%"
	}
	if t := larg - len([]rune(s)); t > 0 {
		switch {
		case m[2] != "" && ok:
			g := ""
			if strings.HasPrefix(s, "-") {
				g, s = "-", s[1:]
			}
			s = g + strings.Repeat("0", t) + s
		case m[1] == "^":
			s = strings.Repeat(" ", t/2) + s + strings.Repeat(" ", t-t/2)
		case m[1] == ">" || (m[1] == "" && ok):
			s = strings.Repeat(" ", t) + s
		default:
			s += strings.Repeat(" ", t)
		}
	}
	return s
}

func parecido(n string, x *Motor, e *escopo) string {
	mel, qm := 3, ""
	if len(n) < 4 {
		mel = 2
	}
	ve := func(c string) {
		if strings.HasPrefix(c, "__") {
			return
		}
		if d := distancia(n, c); d < mel || (d == mel && qm == "") && d < mel {
			mel, qm = d, c
		}
	}
	for q := e; q != nil; q = q.pai {
		for _, c := range ordemNomes(q.v) {
			ve(c)
		}
	}
	for _, c := range ordemNomes(e.glob.v) {
		ve(c)
	}
	for _, c := range ordemNomes(embutidos) {
		ve(c)
	}
	if qm == "" {
		if _, ok := modulos[n]; ok {
			return "de escrever \"import " + n + "\" no começo"
		}
		if t := map[string]string{"true": "True", "false": "False", "null": "None", "none": "None", "nil": "None"}[n]; t != "" {
			return t
		}
	}
	return qm
}
func distancia(a, b string) int {
	p, q := []rune(strings.ToLower(a)), []rune(strings.ToLower(b))
	if len(p)-len(q) > 3 || len(q)-len(p) > 3 {
		return 9
	}
	l := make([]int, len(q)+1)
	for j := range l {
		l[j] = j
	}
	for i := 1; i <= len(p); i++ {
		an := l[0]
		l[0] = i
		for j := 1; j <= len(q); j++ {
			c := an
			if p[i-1] != q[j-1] {
				c++
			}
			an = l[j]
			l[j] = min(c, min(l[j]+1, l[j-1]+1))
		}
	}
	return l[len(q)]
}

// deCsv transforma uma tabela com cabeçalho em lista de dicionários.
func deCsv(b []byte) *Lista {
	s := strings.TrimPrefix(string(b), "\ufeff")
	r := csv.NewReader(strings.NewReader(s))
	l1, _, _ := strings.Cut(s, "\n")
	if strings.Count(l1, ";") > strings.Count(l1, ",") {
		r.Comma = ';'
	}
	r.LazyQuotes = true
	r.FieldsPerRecord = -1
	ls, err := r.ReadAll()
	if err != nil {
		falha(0, "", "não entendi a tabela: %v", err)
	}
	out := &Lista{}
	for i, c := range ls {
		if i == 0 {
			continue
		}
		d := NovoDict()
		for j, h := range ls[0] {
			var v any = ""
			if j < len(c) {
				v = valorCsv(c[j], r.Comma == ';')
			}
			d.Põe(strings.TrimSpace(h), v)
		}
		out.I = append(out.I, d)
	}
	return out
}
func valorCsv(s string, br bool) any {
	s = strings.TrimSpace(s)
	t := s
	if br && strings.Count(t, ",") == 1 {
		t = strings.Replace(strings.ReplaceAll(t, ".", ""), ",", ".", 1)
	}
	if reNum.MatchString(t) {
		if n, err := strconv.ParseInt(t, 10, 64); err == nil {
			return n
		}
		f, _ := strconv.ParseFloat(t, 64)
		return f
	}
	return s
}

func jsonTexto(v any) string {
	lista := func(is []any) string {
		p := make([]string, len(is))
		for i := range is {
			p[i] = jsonTexto(is[i])
		}
		return "[" + strings.Join(p, ", ") + "]"
	}
	switch x := v.(type) {
	case *Lista:
		return lista(x.I)
	case *Tupla:
		return lista(x.I)
	case *Dict:
		p := make([]string, len(x.ch))
		for i, k := range x.ch {
			p[i] = jsonTexto(Texto(k)) + ": " + jsonTexto(x.va[i])
		}
		return "{" + strings.Join(p, ", ") + "}"
	case string:
		var b strings.Builder
		e := json.NewEncoder(&b)
		e.SetEscapeHTML(false)
		e.Encode(x)
		return strings.TrimSuffix(b.String(), "\n")
	case nil:
		return "null"
	case bool:
		return strconv.FormatBool(x)
	case float64:
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return "null"
		}
		return textoFloat(x)
	case int64, *big.Int:
		return Texto(x)
	}
	falha(0, "", "%s não vira JSON", tipoDe(v))
	return ""
}
func deJSON(d *json.Decoder) any {
	t, err := d.Token()
	if err != nil {
		falha(0, "", "o texto não é um JSON válido")
	}
	switch k := t.(type) {
	case json.Delim:
		if k == '[' {
			r := &Lista{I: []any{}}
			for d.More() {
				r.I = append(r.I, deJSON(d))
			}
			d.Token()
			return r
		}
		r := NovoDict()
		for d.More() {
			c := deJSON(d)
			r.Põe(c, deJSON(d))
		}
		d.Token()
		return r
	case json.Number:
		if n, err := k.Int64(); err == nil {
			return n
		}
		f, _ := k.Float64()
		return f
	}
	return t
}
func lerJSON(s string) any {
	d := json.NewDecoder(strings.NewReader(s))
	d.UseNumber()
	return deJSON(d)
}

type sorteio struct{ r *rand.Rand }

func novoSorteio() *sorteio { return &sorteio{rand.New(rand.NewSource(time.Now().UnixNano()))} }

func arred(f float64, c int) float64 {
	s, _ := strconv.ParseFloat(strconv.FormatFloat(f, 'f', max(c, 0), 64), 64)
	if c < 0 {
		p := math.Pow(10, float64(-c))
		return math.RoundToEven(f/p) * p
	}
	return s
}

func init() {
	e := map[string]*Embutida{}
	embutidos = e
	add := func(n string, mi, ma int, f fEmb) { e[n] = &Embutida{n, mi, ma, f} }

	add("print", 0, -1, func(x *Motor, a []any, kw map[string]any) any {
		p := make([]string, len(a))
		for i, v := range a {
			p[i] = x.texto(v, 0)
		}
		x.Amb.Escreve(strings.Join(p, Texto(opc(nil, 0, kw, "sep", " "))) + Texto(opc(nil, 0, kw, "end", "\n")))
		return nil
	})
	add("input", 0, 1, func(x *Motor, a []any, _ map[string]any) any {
		p := ""
		if len(a) > 0 {
			p = x.texto(a[0], 0)
		}
		if x.Amb.Le == nil {
			falha(0, "", "aqui não dá para digitar")
		}
		s, ok := x.Amb.Le(p)
		x.confere()
		if !ok {
			falha(0, "", "a entrada acabou antes de o programa ler tudo")
		}
		return s
	})
	add("len", 1, 1, func(x *Motor, a []any, _ map[string]any) any {
		switch v := a[0].(type) {
		case string:
			return int64(len([]rune(v)))
		case *Lista:
			return int64(len(v.I))
		case *Tupla:
			return int64(len(v.I))
		case *Dict:
			return int64(len(v.ch))
		case faixa:
			return v.n()
		case *PyObj:
			return x.pedePy("len", v)
		case *Objeto:
			if f, c := v.C.busca("__len__"); f != nil {
				return x.chamar(&Metodo{v, f, c}, nil, nil, 0)
			}
		}
		falha(0, "", "%s não tem tamanho", tipoDe(a[0]))
		return nil
	})
	add("range", 1, 3, func(x *Motor, a []any, _ map[string]any) any {
		r := faixa{0, int64(inteiro(a[0], "o range")), 1}
		if len(a) > 1 {
			r.a, r.b = r.b, int64(inteiro(a[1], "o range"))
		}
		if len(a) > 2 {
			if r.p = int64(inteiro(a[2], "o passo")); r.p == 0 {
				falha(0, "", "o passo do range não pode ser zero")
			}
		}
		return r
	})
	add("int", 1, 1, func(x *Motor, a []any, _ map[string]any) any {
		if o, ok := a[0].(*PyObj); ok {
			return x.pedePy("int", o)
		}
		return paraInt(a[0])
	})
	add("float", 1, 1, func(x *Motor, a []any, _ map[string]any) any {
		if o, ok := a[0].(*PyObj); ok {
			return x.pedePy("float", o)
		}
		return paraFloat(a[0])
	})
	add("str", 1, 1, func(x *Motor, a []any, _ map[string]any) any { return x.texto(a[0], 0) })
	add("bool", 1, 1, func(x *Motor, a []any, _ map[string]any) any { return x.verd(a[0], 0) })
	add("list", 0, 1, func(x *Motor, a []any, _ map[string]any) any {
		if len(a) == 0 {
			return &Lista{I: []any{}}
		}
		return &Lista{append([]any{}, x.itens(a[0], 0)...)}
	})
	add("tuple", 1, 1, func(x *Motor, a []any, _ map[string]any) any { return &Tupla{append([]any{}, x.itens(a[0], 0)...)} })
	add("set", 0, 1, func(x *Motor, a []any, _ map[string]any) any {
		d := NovoDict()
		if len(a) > 0 {
			for _, v := range x.itens(a[0], 0) {
				d.Põe(v, true)
			}
		}
		return &Lista{append([]any{}, d.ch...)}
	})
	add("dict", 0, 1, func(x *Motor, a []any, kw map[string]any) any {
		d := NovoDict()
		if len(a) > 0 {
			if o, ok := a[0].(*Dict); ok {
				for i, k := range o.ch {
					d.Põe(k, o.va[i])
				}
			} else {
				for _, p := range x.itens(a[0], 0) {
					q := x.itens(p, 0)
					if len(q) != 2 {
						falha(0, "", "o dict precisa de pares (chave, valor)")
					}
					d.Põe(q[0], q[1])
				}
			}
		}
		for _, k := range ordemNomes(kw) {
			d.Põe(k, kw[k])
		}
		return d
	})
	add("type", 1, 1, func(x *Motor, a []any, _ map[string]any) any { return tipoDe(a[0]) })
	add("abs", 1, 1, func(x *Motor, a []any, _ map[string]any) any {
		if f := numf(a[0], "o valor"); f < 0 {
			return x.conta("-", int64(0), a[0], 0)
		}
		return a[0]
	})
	ext := func(n string, s int) {
		add(n, 1, -1, func(x *Motor, a []any, kw map[string]any) any {
			if len(a) == 1 {
				a = x.itens(a[0], 0)
			}
			if len(a) == 0 {
				if d, ok := kw["default"]; ok {
					return d
				}
				falha(0, "", "%s de uma lista vazia não existe", n)
			}
			q := func(v any) any {
				if f := kw["key"]; f != nil {
					return x.chamar(f, []any{v}, nil, 0)
				}
				return v
			}
			m, mk := a[0], q(a[0])
			for _, v := range a[1:] {
				if k := q(v); comparar(k, mk, 0)*s > 0 {
					m, mk = v, k
				}
			}
			return m
		})
	}
	ext("max", 1)
	ext("min", -1)
	add("sum", 1, 2, func(x *Motor, a []any, _ map[string]any) any {
		s := opc(a, 1, nil, "", int64(0))
		for _, v := range x.itens(a[0], 0) {
			s = x.conta("+", s, v, 0)
		}
		return s
	})
	add("mean", 1, 1, func(x *Motor, a []any, _ map[string]any) any {
		is := x.itens(a[0], 0)
		if len(is) == 0 {
			falha(0, "", "não existe média de uma lista vazia")
		}
		s := 0.0
		for _, v := range is {
			s += numf(v, "cada item")
		}
		return s / float64(len(is))
	})
	add("round", 1, 2, func(x *Motor, a []any, _ map[string]any) any {
		if len(a) == 1 {
			if _, ok := a[0].(int64); ok {
				return a[0]
			}
			return paraInt(math.RoundToEven(numf(a[0], "o valor")))
		}
		return arred(numf(a[0], "o valor"), inteiro(a[1], "as casas"))
	})
	add("sorted", 1, 1, func(x *Motor, a []any, kw map[string]any) any {
		return &Lista{ordenar(x, x.itens(a[0], 0), kw["key"], verdade(kw["reverse"]), 0)}
	})
	add("reversed", 1, 1, func(x *Motor, a []any, _ map[string]any) any {
		is := x.itens(a[0], 0)
		r := make([]any, len(is))
		for i, v := range is {
			r[len(is)-1-i] = v
		}
		return &Lista{r}
	})
	add("enumerate", 1, 2, func(x *Motor, a []any, kw map[string]any) any {
		n := int64(inteiro(opc(a, 1, kw, "start", int64(0)), "o início"))
		r := []any{}
		for _, v := range x.itens(a[0], 0) {
			r = append(r, &Tupla{[]any{n, v}})
			n++
		}
		return &Lista{r}
	})
	add("zip", 1, -1, func(x *Motor, a []any, _ map[string]any) any {
		r := []any{}
		for i := 0; ; i++ {
			t := make([]any, len(a))
			for j, v := range a {
				is := x.itens(v, 0)
				if i >= len(is) {
					return &Lista{r}
				}
				t[j] = is[i]
			}
			r = append(r, &Tupla{t})
		}
	})
	add("map", 2, 2, func(x *Motor, a []any, _ map[string]any) any {
		r := []any{}
		x.percorrer(a[1], 0, func(v any) bool { r = append(r, x.chamar(a[0], []any{v}, nil, 0)); return true })
		return &Lista{r}
	})
	add("filter", 2, 2, func(x *Motor, a []any, _ map[string]any) any {
		r := []any{}
		x.percorrer(a[1], 0, func(v any) bool {
			if x.verd(x.chamar(a[0], []any{v}, nil, 0), 0) {
				r = append(r, v)
			}
			return true
		})
		return &Lista{r}
	})
	add("any", 1, 1, func(x *Motor, a []any, _ map[string]any) any {
		r := false
		x.percorrer(a[0], 0, func(v any) bool { r = x.verd(v, 0); return !r })
		return r
	})
	add("all", 1, 1, func(x *Motor, a []any, _ map[string]any) any {
		r := true
		x.percorrer(a[0], 0, func(v any) bool { r = x.verd(v, 0); return r })
		return r
	})
	add("chr", 1, 1, func(x *Motor, a []any, _ map[string]any) any { return string(rune(inteiro(a[0], "o código"))) })
	add("ord", 1, 1, func(x *Motor, a []any, _ map[string]any) any {
		r := []rune(txt(a[0], "a letra"))
		if len(r) != 1 {
			falha(0, "", "ord recebe uma letra só")
		}
		return int64(r[0])
	})
	add("isinstance", 2, 2, func(x *Motor, a []any, _ map[string]any) any {
		if c, ok := a[1].(*Classe); ok {
			o, ok := a[0].(*Objeto)
			if !ok {
				return false
			}
			for k := o.C; k != nil; k = k.Pai {
				if k == c {
					return true
				}
			}
			return false
		}
		if b, ok := a[1].(*Embutida); ok {
			return tipoDe(a[0]) == b.nome
		}
		return tipoDe(a[0]) == a[1]
	})
	add("read_file", 1, 1, func(x *Motor, a []any, _ map[string]any) any { return string(x.ler(txt(a[0], "o nome do arquivo"))) })
	add("write_file", 2, 2, func(x *Motor, a []any, _ map[string]any) any {
		x.gravar(txt(a[0], "o nome do arquivo"), []byte(x.texto(a[1], 0)))
		return nil
	})
	add("read_csv", 1, 1, func(x *Motor, a []any, _ map[string]any) any {
		s := txt(a[0], "o nome do arquivo")
		if strings.Contains(s, "\n") {
			return deCsv([]byte(s))
		}
		return deCsv(x.ler(s))
	})
	add("column", 2, 2, func(x *Motor, a []any, _ map[string]any) any {
		var ns []any
		if l, ok := a[1].(*Lista); ok {
			ns = l.I
		}
		r := []any{}
		for _, d := range x.itens(a[0], 0) {
			if ns == nil {
				r = append(r, x.item(d, a[1], 0))
				continue
			}
			t := make([]any, len(ns))
			for i, n := range ns {
				t[i] = x.item(d, n, 0)
			}
			r = append(r, &Lista{t})
		}
		return &Lista{r}
	})
	graf := func(tipo string) fEmb {
		return func(x *Motor, a []any, kw map[string]any) any {
			g := Graf{Tipo: tipo}
			ys := x.itens(a[0], 0)
			if len(a) > 1 {
				if s, ok := a[1].(string); ok {
					g.Titulo = s
				} else {
					xs := ys
					ys = x.itens(a[1], 0)
					if len(xs) != len(ys) {
						falha(0, "", "as duas listas do gráfico precisam ter o mesmo tamanho (%d e %d)", len(xs), len(ys))
					}
					for i, v := range xs {
						if f, ok := numero(v); ok && tipo != "bar" {
							g.X = append(g.X, f)
						} else {
							g.X = append(g.X, float64(i))
							g.Nomes = append(g.Nomes, x.texto(v, 0))
						}
					}
				}
			}
			if len(g.X) == 0 {
				for i := range ys {
					g.X = append(g.X, float64(i))
				}
			}
			for _, v := range ys {
				g.Y = append(g.Y, numf(v, "cada valor do gráfico"))
			}
			if t := opc(a, 2, kw, "title", nil); t != nil {
				g.Titulo = x.texto(t, 0)
			}
			if x.Amb.Grafico != nil {
				x.Amb.Grafico(g)
			} else {
				x.Amb.Escreve(grafTexto(g))
			}
			return nil
		}
	}
	add("plot", 1, 3, graf("line"))
	add("scatter", 2, 3, graf("dots"))
	add("bars", 1, 3, graf("bar"))

	/* ---------- métodos ---------- */
	metodos = map[string]map[string]*Embutida{}
	met := func(t, n string, mi, ma int, f fEmb) {
		if metodos[t] == nil {
			metodos[t] = map[string]*Embutida{}
		}
		metodos[t][n] = &Embutida{n, mi, ma, f}
		if ma != 0 {
			metodosComArg[n] = true
		}
	}
	s := func(n string, f func(s string) any) {
		met("str", n, 0, 0, func(_ *Motor, a []any, _ map[string]any) any { return f(a[0].(string)) })
	}
	s("upper", func(s string) any { return strings.ToUpper(s) })
	s("lower", func(s string) any { return strings.ToLower(s) })
	s("title", func(s string) any {
		r := []rune(strings.ToLower(s))
		for i := range r {
			if i == 0 || !unicode.IsLetter(r[i-1]) {
				r[i] = unicode.ToUpper(r[i])
			}
		}
		return string(r)
	})
	s("capitalize", func(s string) any {
		r := []rune(strings.ToLower(s))
		if len(r) > 0 {
			r[0] = unicode.ToUpper(r[0])
		}
		return string(r)
	})
	todas := func(f func(rune) bool) func(string) any {
		return func(s string) any {
			for _, c := range s {
				if !f(c) {
					return false
				}
			}
			return s != ""
		}
	}
	s("isdigit", todas(unicode.IsDigit))
	s("isalpha", todas(unicode.IsLetter))
	s("isupper", func(s string) any { return s == strings.ToUpper(s) && s != strings.ToLower(s) })
	s("islower", func(s string) any { return s == strings.ToLower(s) && s != strings.ToUpper(s) })
	apara := func(n string, f func(s, c string) string) {
		met("str", n, 0, 1, func(_ *Motor, a []any, _ map[string]any) any {
			c := " \t\n\r"
			if len(a) > 1 {
				c = txt(a[1], "o que tirar")
			}
			return f(a[0].(string), c)
		})
	}
	apara("strip", strings.Trim)
	apara("lstrip", strings.TrimLeft)
	apara("rstrip", strings.TrimRight)
	met("str", "split", 0, 1, func(_ *Motor, a []any, _ map[string]any) any {
		var p []string
		if len(a) > 1 && a[1] != nil {
			q := txt(a[1], "o separador")
			if q == "" {
				falha(0, "Para separar letra por letra, use list(texto).", "o separador está vazio")
			}
			p = strings.Split(a[0].(string), q)
		} else {
			p = strings.Fields(a[0].(string))
		}
		r := make([]any, len(p))
		for i := range p {
			r[i] = p[i]
		}
		return &Lista{r}
	})
	met("str", "join", 1, 1, func(x *Motor, a []any, _ map[string]any) any {
		p := []string{}
		for _, v := range x.itens(a[1], 0) {
			p = append(p, x.texto(v, 0))
		}
		return strings.Join(p, a[0].(string))
	})
	met("str", "replace", 2, 2, func(_ *Motor, a []any, _ map[string]any) any {
		return strings.ReplaceAll(a[0].(string), txt(a[1], "o texto antigo"), txt(a[2], "o texto novo"))
	})
	met("str", "startswith", 1, 1, func(_ *Motor, a []any, _ map[string]any) any {
		return strings.HasPrefix(a[0].(string), txt(a[1], "o começo"))
	})
	met("str", "endswith", 1, 1, func(_ *Motor, a []any, _ map[string]any) any {
		return strings.HasSuffix(a[0].(string), txt(a[1], "o final"))
	})
	met("str", "find", 1, 1, func(_ *Motor, a []any, _ map[string]any) any {
		i := strings.Index(a[0].(string), txt(a[1], "o texto"))
		if i < 0 {
			return int64(-1)
		}
		return int64(len([]rune(a[0].(string)[:i])))
	})
	met("str", "count", 1, 1, func(_ *Motor, a []any, _ map[string]any) any {
		return int64(strings.Count(a[0].(string), txt(a[1], "o texto")))
	})
	li := func(a []any) *Lista { return a[0].(*Lista) }
	met("list", "append", 1, 1, func(_ *Motor, a []any, _ map[string]any) any { li(a).I = append(li(a).I, a[1]); return nil })
	met("list", "extend", 1, 1, func(x *Motor, a []any, _ map[string]any) any {
		li(a).I = append(li(a).I, x.itens(a[1], 0)...)
		return nil
	})
	met("list", "insert", 2, 2, func(_ *Motor, a []any, _ map[string]any) any {
		l := li(a)
		i := inteiro(a[1], "a posição")
		if i < 0 {
			i += len(l.I)
		}
		i = max(0, min(i, len(l.I)))
		l.I = append(l.I, nil)
		copy(l.I[i+1:], l.I[i:])
		l.I[i] = a[2]
		return nil
	})
	met("list", "pop", 0, 1, func(x *Motor, a []any, _ map[string]any) any {
		l := li(a)
		p := x.posicao(opc(a, 1, nil, "", int64(-1)), len(l.I), 0)
		v := l.I[p]
		l.I = append(l.I[:p], l.I[p+1:]...)
		return v
	})
	acha := func(l *Lista, v any) int {
		for i, q := range l.I {
			if igual(q, v) {
				return i
			}
		}
		falha(0, "", "%s não está na lista", repr(v))
		return 0
	}
	met("list", "remove", 1, 1, func(_ *Motor, a []any, _ map[string]any) any {
		i := acha(li(a), a[1])
		li(a).I = append(li(a).I[:i], li(a).I[i+1:]...)
		return nil
	})
	met("list", "index", 1, 1, func(_ *Motor, a []any, _ map[string]any) any { return int64(acha(li(a), a[1])) })
	met("list", "count", 1, 1, func(_ *Motor, a []any, _ map[string]any) any {
		n := int64(0)
		for _, q := range li(a).I {
			if igual(q, a[1]) {
				n++
			}
		}
		return n
	})
	met("list", "sort", 0, 0, func(x *Motor, a []any, kw map[string]any) any {
		li(a).I = ordenar(x, li(a).I, kw["key"], verdade(kw["reverse"]), 0)
		return nil
	})
	met("list", "reverse", 0, 0, func(_ *Motor, a []any, _ map[string]any) any {
		q := li(a).I
		for i, j := 0, len(q)-1; i < j; i, j = i+1, j-1 {
			q[i], q[j] = q[j], q[i]
		}
		return nil
	})
	met("list", "clear", 0, 0, func(_ *Motor, a []any, _ map[string]any) any { li(a).I = []any{}; return nil })
	met("list", "copy", 0, 0, func(_ *Motor, a []any, _ map[string]any) any { return &Lista{append([]any{}, li(a).I...)} })
	di := func(a []any) *Dict { return a[0].(*Dict) }
	met("dict", "keys", 0, 0, func(_ *Motor, a []any, _ map[string]any) any { return &Lista{append([]any{}, di(a).ch...)} })
	met("dict", "values", 0, 0, func(_ *Motor, a []any, _ map[string]any) any { return &Lista{append([]any{}, di(a).va...)} })
	met("dict", "items", 0, 0, func(_ *Motor, a []any, _ map[string]any) any {
		r := []any{}
		for i, k := range di(a).ch {
			r = append(r, &Tupla{[]any{k, di(a).va[i]}})
		}
		return &Lista{r}
	})
	met("dict", "get", 1, 2, func(_ *Motor, a []any, _ map[string]any) any {
		if v, ok := di(a).Pega(a[1]); ok {
			return v
		}
		return opc(a, 2, nil, "", nil)
	})
	met("dict", "pop", 1, 2, func(_ *Motor, a []any, _ map[string]any) any {
		v, ok := di(a).Tira(a[1])
		if !ok {
			if len(a) > 2 {
				return a[2]
			}
			falha(0, "", "a chave %s não existe", repr(a[1]))
		}
		return v
	})
	met("dict", "update", 1, 1, func(_ *Motor, a []any, _ map[string]any) any {
		o, ok := a[1].(*Dict)
		if !ok {
			falha(0, "", "o update recebe outro dicionário")
		}
		for i, k := range o.ch {
			di(a).Põe(k, o.va[i])
		}
		return nil
	})
	met("dict", "copy", 0, 0, func(_ *Motor, a []any, _ map[string]any) any {
		d := NovoDict()
		for i, k := range di(a).ch {
			d.Põe(k, di(a).va[i])
		}
		return d
	})

	/* ---------- módulos ---------- */
	modulos = map[string]func() map[string]any{
		"math": func() map[string]any {
			m := map[string]any{"pi": math.Pi, "e": math.E, "inf": math.Inf(1)}
			for n, f := range map[string]func(float64) float64{"sin": math.Sin, "cos": math.Cos, "tan": math.Tan, "asin": math.Asin, "acos": math.Acos, "atan": math.Atan, "exp": math.Exp, "log10": math.Log10, "log2": math.Log2, "radians": func(v float64) float64 { return v * math.Pi / 180 }, "degrees": func(v float64) float64 { return v * 180 / math.Pi }} {
				m[n] = &Embutida{n, 1, 1, func(_ *Motor, a []any, _ map[string]any) any {
					r := f(numf(a[0], "o valor"))
					if math.IsNaN(r) || math.IsInf(r, 0) {
						falha(0, "", "%s de %s não existe", n, Texto(a[0]))
					}
					return r
				}}
			}
			m["sqrt"] = &Embutida{"sqrt", 1, 1, func(_ *Motor, a []any, _ map[string]any) any {
				v := numf(a[0], "o valor")
				if v < 0 {
					falha(0, "", "não existe raiz quadrada de número negativo")
				}
				return math.Sqrt(v)
			}}
			m["log"] = &Embutida{"log", 1, 2, func(_ *Motor, a []any, _ map[string]any) any {
				v := numf(a[0], "o valor")
				if v <= 0 {
					falha(0, "", "o log precisa de um número maior que zero")
				}
				if len(a) > 1 {
					return math.Log(v) / math.Log(numf(a[1], "a base"))
				}
				return math.Log(v)
			}}
			for n, f := range map[string]func(float64) float64{"floor": math.Floor, "ceil": math.Ceil} {
				m[n] = &Embutida{n, 1, 1, func(_ *Motor, a []any, _ map[string]any) any { return paraInt(f(numf(a[0], "o valor"))) }}
			}
			m["pow"] = &Embutida{"pow", 2, 2, func(_ *Motor, a []any, _ map[string]any) any {
				return math.Pow(numf(a[0], "a base"), numf(a[1], "o expoente"))
			}}
			m["factorial"] = &Embutida{"factorial", 1, 1, func(_ *Motor, a []any, _ map[string]any) any {
				n := inteiro(a[0], "o valor")
				if n < 0 || n > 5000 {
					falha(0, "", "o fatorial vai de 0 até 5000")
				}
				return menor(new(big.Int).MulRange(1, int64(n)))
			}}
			return m
		},
		"random": func() map[string]any {
			return map[string]any{
				"random": &Embutida{"random", 0, 0, func(x *Motor, _ []any, _ map[string]any) any { return x.sorte.r.Float64() }},
				"randint": &Embutida{"randint", 2, 2, func(x *Motor, a []any, _ map[string]any) any {
					p, q := inteiro(a[0], "o menor"), inteiro(a[1], "o maior")
					if p > q {
						falha(0, "", "o primeiro número precisa ser o menor")
					}
					return int64(p + x.sorte.r.Intn(q-p+1))
				}},
				"uniform": &Embutida{"uniform", 2, 2, func(x *Motor, a []any, _ map[string]any) any {
					p, q := numf(a[0], "o menor"), numf(a[1], "o maior")
					return p + (q-p)*x.sorte.r.Float64()
				}},
				"choice": &Embutida{"choice", 1, 1, func(x *Motor, a []any, _ map[string]any) any {
					is := x.itens(a[0], 0)
					if len(is) == 0 {
						falha(0, "", "não dá para sortear de uma lista vazia")
					}
					return is[x.sorte.r.Intn(len(is))]
				}},
				"shuffle": &Embutida{"shuffle", 1, 1, func(x *Motor, a []any, _ map[string]any) any {
					l, ok := a[0].(*Lista)
					if !ok {
						falha(0, "", "o shuffle embaralha uma lista")
					}
					x.sorte.r.Shuffle(len(l.I), func(i, j int) { l.I[i], l.I[j] = l.I[j], l.I[i] })
					return nil
				}},
				"seed": &Embutida{"seed", 1, 1, func(x *Motor, a []any, _ map[string]any) any {
					x.sorte.r = rand.New(rand.NewSource(int64(inteiro(a[0], "a semente"))))
					return nil
				}},
			}
		},
		"time": func() map[string]any {
			return map[string]any{
				"time": &Embutida{"time", 0, 0, func(*Motor, []any, map[string]any) any { return float64(time.Now().UnixMicro()) / 1e6 }},
				"now":  &Embutida{"now", 0, 0, func(*Motor, []any, map[string]any) any { return time.Now().Format("02/01/2006 15:04:05") }},
				"sleep": &Embutida{"sleep", 1, 1, func(x *Motor, a []any, _ map[string]any) any {
					f := time.Now().Add(time.Duration(numf(a[0], "os segundos") * float64(time.Second)))
					for {
						x.confere()
						r := time.Until(f)
						if r <= 0 {
							return nil
						}
						time.Sleep(min(r, 50*time.Millisecond))
					}
				}},
			}
		},
		"json": func() map[string]any {
			return map[string]any{
				"dumps": &Embutida{"dumps", 1, 1, func(_ *Motor, a []any, _ map[string]any) any { return jsonTexto(a[0]) }},
				"loads": &Embutida{"loads", 1, 1, func(_ *Motor, a []any, _ map[string]any) any { return lerJSON(txt(a[0], "o JSON")) }},
			}
		},
	}
	iniciarIA(add, met)
}

func grafTexto(g Graf) string {
	var b strings.Builder
	if g.Titulo != "" {
		b.WriteString(g.Titulo + "\n")
	}
	m := 0.0
	for _, y := range g.Y {
		m = math.Max(m, math.Abs(y))
	}
	p := max(1, (len(g.Y)+29)/30)
	for i := 0; i < len(g.Y); i += p {
		n := textoFloat(g.X[i])
		if i < len(g.Nomes) {
			n = g.Nomes[i]
		}
		c := 0
		if m > 0 {
			c = int(math.Abs(g.Y[i]) / m * 40)
		}
		fmt.Fprintf(&b, "%12s | %s %s\n", n, strings.Repeat("█", c), strconv.FormatFloat(g.Y[i], 'g', 5, 64))
	}
	return b.String()
}
