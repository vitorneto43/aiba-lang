package motor

// A parte de inteligência artificial da Aiba: redes neurais, textos, grupos e imagens, sem biblioteca de fora.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"math/rand"
	"regexp"
	"sort"
	"strings"
)

type camada struct {
	N, M int         // entradas, saídas
	W    [][]float64 // M x (N+1), o último é o viés
}
type Modelo struct {
	Nome    string           `json:"nome"`
	Tipo    string           `json:"tipo"` // number, class ou text
	N       int              `json:"entradas"`
	Med     []float64        `json:"media"`
	Des     []float64        `json:"desvio"`
	YM, YD  float64          `json:"-"`
	Y       [2]float64       `json:"y"`
	Redes   []*camada        `json:"camadas"`
	Classes []string         `json:"classes"`
	ClTipo  string           `json:"tipo_classe"`
	Voc     map[string][]int `json:"palavras,omitempty"`
	Tot     []int            `json:"totais,omitempty"`
	Docs    []int            `json:"exemplos,omitempty"`
	Acerto  float64          `json:"acerto"`
	Teste   *float64         `json:"teste"`
	Perda   []float64        `json:"perda"`
	Versao  int              `json:"versao"`
}

func (m *Modelo) resumo() string {
	t := map[string]string{"number": "prevê números", "class": "escolhe entre " + strings.Join(m.Classes, ", "), "text": "lê textos e escolhe entre " + strings.Join(m.Classes, ", ")}[m.Tipo]
	if len(m.Classes) > 8 {
		t = fmt.Sprintf("escolhe entre %d opções", len(m.Classes))
	}
	s := fmt.Sprintf("IA %s: %s. Acerto no treino: %.0f%%", m.Nome, t, m.Acerto*100)
	if m.Teste != nil {
		s += fmt.Sprintf(". Acerto no teste: %.0f%%", *m.Teste*100)
	}
	return s
}
func (m *Modelo) attr(n string) (any, bool) {
	switch n {
	case "score":
		return m.Acerto, true
	case "test_score":
		if m.Teste == nil {
			return nil, true
		}
		return *m.Teste, true
	case "type":
		return m.Tipo, true
	case "classes":
		r := []any{}
		for i := range m.Classes {
			r = append(r, m.classe(i))
		}
		return &Lista{r}, true
	case "loss":
		r := make([]any, len(m.Perda))
		for i, v := range m.Perda {
			r[i] = v
		}
		return &Lista{r}, true
	}
	return nil, false
}
func (m *Modelo) classe(i int) any {
	if m.ClTipo == "bool" {
		return m.Classes[i] == "True"
	}
	if m.ClTipo == "json" {
		return lerJSON(m.Classes[i])
	}
	return m.Classes[i]
}

/* ---------- rede neural ---------- */

func (c *camada) passa(x []float64) []float64 {
	o := make([]float64, c.M)
	for j, w := range c.W {
		s := w[c.N]
		for i, v := range x {
			s += w[i] * v
		}
		o[j] = s
	}
	return o
}
func suavizar(z []float64) []float64 {
	m := math.Inf(-1)
	for _, v := range z {
		m = math.Max(m, v)
	}
	s := 0.0
	o := make([]float64, len(z))
	for i, v := range z {
		o[i] = math.Exp(v - m)
		s += o[i]
	}
	for i := range o {
		o[i] /= s
	}
	return o
}
func (m *Modelo) normal(x []float64) []float64 {
	o := make([]float64, len(x))
	for i, v := range x {
		o[i] = (v - m.Med[i]) / m.Des[i]
	}
	return o
}
func (m *Modelo) saida(x []float64) []float64 {
	a := m.normal(x)
	for i, c := range m.Redes {
		a = c.passa(a)
		if i < len(m.Redes)-1 {
			for j := range a {
				a[j] = math.Tanh(a[j])
			}
		}
	}
	if m.Tipo == "class" {
		return suavizar(a)
	}
	a[0] = a[0]*m.Y[1] + m.Y[0]
	return a
}

func (x *Motor) treinarRede(m *Modelo, X [][]float64, T [][]float64, ocultas []int, epocas int, passo float64, mostra bool) {
	r := rand.New(rand.NewSource(42))
	tam := append(append([]int{m.N}, ocultas...), len(T[0]))
	m.Redes = nil
	for i := 0; i+1 < len(tam); i++ {
		c := &camada{N: tam[i], M: tam[i+1]}
		k := math.Sqrt(2 / float64(tam[i]+tam[i+1]))
		for j := 0; j < c.M; j++ {
			w := make([]float64, c.N+1)
			for q := range w[:c.N] {
				w[q] = r.NormFloat64() * k
			}
			c.W = append(c.W, w)
		}
		m.Redes = append(m.Redes, c)
	}
	Z := make([][]float64, len(X))
	for i := range X {
		Z[i] = m.normal(X[i])
	}
	zero := func() [][][]float64 {
		g := make([][][]float64, len(m.Redes))
		for i, c := range m.Redes {
			g[i] = make([][]float64, c.M)
			for j := range g[i] {
				g[i][j] = make([]float64, c.N+1)
			}
		}
		return g
	}
	mo, ve, g := zero(), zero(), zero()
	ord := r.Perm(len(X))
	lote := 32
	if len(X) <= 64 {
		lote = len(X)
	}
	t := 0
	ult := len(m.Redes) - 1
	at := make([][]float64, len(m.Redes)+1)
	guarda := max(1, epocas/100)
	for ep := 0; ep < epocas; ep++ {
		r.Shuffle(len(ord), func(i, j int) { ord[i], ord[j] = ord[j], ord[i] })
		perda := 0.0
		lr := passo * (1 - .9*float64(ep)/float64(epocas))
		for ini := 0; ini < len(ord); ini += lote {
			x.confere()
			cede(4096)
			ls := ord[ini:min(ini+lote, len(ord))]
			for _, i := range ls {
				at[0] = Z[i]
				for k, c := range m.Redes {
					at[k+1] = c.passa(at[k])
					if k < ult {
						for j := range at[k+1] {
							at[k+1][j] = math.Tanh(at[k+1][j])
						}
					}
				}
				o := at[ult+1]
				if m.Tipo == "class" {
					o = suavizar(o)
				}
				d := make([]float64, len(o))
				for j := range o {
					d[j] = o[j] - T[i][j]
					if m.Tipo == "class" {
						if T[i][j] > 0 {
							perda -= math.Log(math.Max(o[j], 1e-12))
						}
					} else {
						perda += d[j] * d[j]
					}
				}
				for k := ult; k >= 0; k-- {
					c := m.Redes[k]
					var an []float64
					if k > 0 {
						an = make([]float64, c.N)
					}
					for j, w := range c.W {
						gj := g[k][j]
						dj := d[j]
						for q, v := range at[k] {
							gj[q] += dj * v
							if an != nil {
								an[q] += dj * w[q]
							}
						}
						gj[c.N] += dj
					}
					if k > 0 {
						for q := range an {
							an[q] *= 1 - at[k][q]*at[k][q]
						}
						d = an
					}
				}
			}
			t++
			c1, c2 := 1-math.Pow(.9, float64(t)), 1-math.Pow(.999, float64(t))
			for k, c := range m.Redes {
				for j, w := range c.W {
					for q := range w {
						v := g[k][j][q]/float64(len(ls)) + 1e-5*w[q]
						g[k][j][q] = 0
						mo[k][j][q] = .9*mo[k][j][q] + .1*v
						ve[k][j][q] = .999*ve[k][j][q] + .001*v*v
						w[q] -= lr * (mo[k][j][q] / c1) / (math.Sqrt(ve[k][j][q]/c2) + 1e-8)
					}
				}
			}
		}
		perda /= float64(len(X))
		if math.IsNaN(perda) {
			falha(0, "Diminua o rate (por exemplo, rate 0.001).", "o treino se perdeu: os números ficaram grandes demais")
		}
		if ep%guarda == 0 || ep == epocas-1 {
			m.Perda = append(m.Perda, perda)
		}
		if mostra && (ep%max(1, epocas/10) == 0 || ep == epocas-1) {
			x.Amb.Escreve(fmt.Sprintf("treino %d de %d, erro %.4f\n", ep+1, epocas, perda))
		}
	}
}

// reta tenta explicar os dados com uma conta simples, antes de usar rede neural.
func (m *Modelo) reta(X [][]float64, y []float64) bool {
	return m.reta1(X, y, 0) || m.reta1(X, y, 1e-6)
}
func (m *Modelo) reta1(X [][]float64, y []float64, freio float64) bool {
	n := m.N
	A := make([][]float64, n+1)
	for i := range A {
		A[i] = make([]float64, n+2)
	}
	for k := range X {
		z := append(m.normal(X[k]), 1)
		for i := range z {
			for j := range z {
				A[i][j] += z[i] * z[j]
			}
			A[i][n+1] += z[i] * y[k]
		}
	}
	for i := 0; i < n; i++ {
		A[i][i] += freio * float64(len(X))
	}
	w := resolver(A)
	if w == nil {
		return false
	}
	m.Redes = []*camada{{N: n, M: 1, W: [][]float64{w}}}
	return true
}
func resolver(A [][]float64) []float64 {
	n := len(A)
	for c := 0; c < n; c++ {
		p := c
		for r := c + 1; r < n; r++ {
			if math.Abs(A[r][c]) > math.Abs(A[p][c]) {
				p = r
			}
		}
		if math.Abs(A[p][c]) < 1e-9*A[n-1][n-1]+1e-12 {
			return nil
		}
		A[c], A[p] = A[p], A[c]
		for r := 0; r < n; r++ {
			if r != c {
				f := A[r][c] / A[c][c]
				for k := c; k <= n; k++ {
					A[r][k] -= f * A[c][k]
				}
			}
		}
	}
	w := make([]float64, n)
	for i := range w {
		w[i] = A[i][n] / A[i][i]
	}
	return w
}

/* ---------- preparar os dados ---------- */

func (x *Motor) linha(v any) []float64 {
	switch v.(type) {
	case *Lista, *Tupla, *PyObj:
		is := x.itens(v, 0)
		r := make([]float64, 0, len(is))
		for _, i := range is {
			if s, ok := i.(string); ok {
				falha(0, "Troque o texto por número, por exemplo sim = 1 e não = 0.", "a IA achou o texto %s no meio dos números", repr(s))
			}
			_, l := i.(*Lista)
			_, p := i.(*PyObj)
			if l || p { // imagem em linhas
				r = append(r, x.linha(i)...)
				continue
			}
			r = append(r, numf(i, "cada dado"))
		}
		return r
	case *Dict:
		return x.linha(&Lista{v.(*Dict).va})
	}
	return []float64{numf(v, "cada exemplo")}
}
func rotulo(v any) (string, string) {
	switch q := v.(type) {
	case string:
		return q, "str"
	case bool:
		return Texto(q), "bool"
	}
	return jsonTexto(v), "json"
}

type opcoes struct {
	nome    string
	ocultas []int
	temOc   bool
	epocas  int
	passo   float64
	teste   float64
	mostra  bool
	classe  bool
}

func (x *Motor) treinar(xs, ys []any, o opcoes) *Modelo {
	if len(xs) != len(ys) {
		falha(0, "Cada exemplo precisa da sua resposta.", "são %d exemplos e %d respostas", len(xs), len(ys))
	}
	if len(xs) < 2 {
		falha(0, "Com 10 ou mais, ela já aprende melhor.", "a IA precisa de pelo menos 2 exemplos para aprender")
	}
	if o.nome == "" {
		o.nome = "sem nome"
	}
	if o.teste > 0 {
		n := int(math.Round(float64(len(xs)) * o.teste))
		if n < 1 || len(xs)-n < 2 {
			falha(0, "", "são poucos exemplos para separar uma parte para o teste")
		}
		p := rand.New(rand.NewSource(7)).Perm(len(xs))
		var a, b, c, d []any
		for i, j := range p {
			if i < n {
				c, d = append(c, xs[j]), append(d, ys[j])
			} else {
				a, b = append(a, xs[j]), append(b, ys[j])
			}
		}
		o.teste = 0
		m := x.treinar(a, b, o)
		t := x.testar(m, c, d)
		m.Teste = &t
		return m
	}
	m := &Modelo{Nome: o.nome, Versao: 1, Y: [2]float64{0, 1}}
	_, texto := xs[0].(string)
	num := !o.classe && !texto
	for _, y := range ys {
		if _, b := y.(bool); b {
			num = false
		}
		if _, ok := numero(y); !ok {
			num = false
		}
	}
	idx := make([]int, len(ys))
	if !num {
		pos := map[string]int{}
		for i, y := range ys {
			r, t := rotulo(y)
			if m.ClTipo != "" && m.ClTipo != t {
				falha(0, "", "as respostas precisam ser todas do mesmo tipo")
			}
			m.ClTipo = t
			if _, ok := pos[r]; !ok {
				pos[r] = 0
				m.Classes = append(m.Classes, r)
			}
			_ = i
		}
		sort.Strings(m.Classes)
		for i, c := range m.Classes {
			pos[c] = i
		}
		for i, y := range ys {
			r, _ := rotulo(y)
			idx[i] = pos[r]
		}
		if len(m.Classes) < 2 {
			falha(0, "Dê exemplos de pelo menos duas respostas diferentes.", "todas as respostas são iguais, então não há o que aprender")
		}
	}
	if texto {
		m.Tipo = "text"
		m.Voc = map[string][]int{}
		m.Tot, m.Docs = make([]int, len(m.Classes)), make([]int, len(m.Classes))
		for i, v := range xs {
			m.Docs[idx[i]]++
			for _, p := range pistas(txt(v, "cada exemplo")) {
				if m.Voc[p] == nil {
					m.Voc[p] = make([]int, len(m.Classes))
				}
				m.Voc[p][idx[i]]++
				m.Tot[idx[i]]++
			}
		}
		m.Acerto = x.testar(m, xs, ys)
		return m
	}
	X := make([][]float64, len(xs))
	for i, v := range xs {
		X[i] = x.linha(v)
		if len(X[i]) != len(X[0]) {
			falha(0, "", "o exemplo %d tem %d números, mas o primeiro tem %d", i+1, len(X[i]), len(X[0]))
		}
	}
	m.N = len(X[0])
	if m.N == 0 {
		falha(0, "", "os exemplos estão vazios")
	}
	m.Med, m.Des = make([]float64, m.N), make([]float64, m.N)
	for j := range m.Med {
		c := make([]float64, len(X))
		for i := range X {
			c[i] = X[i][j]
		}
		m.Med[j], m.Des[j] = mediaDesvio(c)
	}
	T := make([][]float64, len(X))
	m.Tipo = "class"
	if num {
		m.Tipo = "number"
		y := make([]float64, len(ys))
		for i := range ys {
			y[i], _ = numero(ys[i])
		}
		m.Y[0], m.Y[1] = mediaDesvio(y)
		for i := range y {
			y[i] = (y[i] - m.Y[0]) / m.Y[1]
			T[i] = []float64{y[i]}
		}
		if !o.temOc && len(X) > m.N && m.reta(X, y) {
			if m.Acerto = x.testar(m, xs, ys); m.Acerto > .995 {
				if o.mostra {
					x.Amb.Escreve("uma conta simples já explica estes dados\n")
				}
				return m
			}
		}
	} else {
		for i := range T {
			T[i] = make([]float64, len(m.Classes))
			T[i][idx[i]] = 1
		}
	}
	if !o.temOc {
		o.ocultas = []int{min(24, max(8, m.N))}
	}
	if o.epocas == 0 {
		o.epocas = max(20, min(1500, 90000/len(X)))
	}
	if o.passo == 0 {
		o.passo = .02
	}
	x.treinarRede(m, X, T, o.ocultas, o.epocas, o.passo, o.mostra)
	m.Acerto = x.testar(m, xs, ys)
	return m
}
func mediaDesvio(v []float64) (float64, float64) {
	s := 0.0
	for _, q := range v {
		s += q
	}
	s /= float64(len(v))
	d := 0.0
	for _, q := range v {
		d += (q - s) * (q - s)
	}
	d = math.Sqrt(d / float64(len(v)))
	if d < 1e-9 {
		d = 1
	}
	return s, d
}

func (x *Motor) chances(m *Modelo, v any) []float64 {
	if m.Tipo == "text" {
		z := make([]float64, len(m.Classes))
		tot := 0
		for _, d := range m.Docs {
			tot += d
		}
		ps := pistas(txt(v, "o texto para a IA"))
		for c := range z {
			z[c] = math.Log(float64(m.Docs[c]) / float64(tot))
			for _, p := range ps {
				if q := m.Voc[p]; q != nil {
					z[c] += math.Log((float64(q[c]) + .5) / (float64(m.Tot[c]) + .5*float64(len(m.Voc))))
				}
			}
		}
		return suavizar(z)
	}
	l := x.linha(v)
	if len(l) != m.N {
		falha(0, "", "esta IA aprendeu com %d número(s) por exemplo, mas recebeu %d", m.N, len(l))
	}
	return m.saida(l)
}
func maior(p []float64) int {
	k := 0
	for i := range p {
		if p[i] > p[k] {
			k = i
		}
	}
	return k
}
func (x *Motor) prever1(m *Modelo, v any) any {
	p := x.chances(m, v)
	if m.Tipo == "number" {
		r := p[0]
		if a := arred(r, 9); math.Abs(r) < 1e6 && math.Abs(r-a) < 1e-9*math.Max(1, math.Abs(r)) {
			r = a
		}
		return r
	}
	return m.classe(maior(p))
}
func (x *Motor) prever(m *Modelo, a []any, l int) any {
	defer na(l)
	if len(a) == 0 {
		falha(l, "", "diga o que a IA deve analisar")
	}
	if len(a) > 1 {
		return x.prever1(m, &Lista{a})
	}
	// vários exemplos de uma vez
	if q, ok := a[0].(*Lista); ok && len(q.I) > 0 {
		_, dentro := q.I[0].(*Lista)
		_, texto := q.I[0].(string)
		if (dentro && m.N != tamanho(q)) || texto && m.Tipo == "text" {
			r := make([]any, len(q.I))
			for i, v := range q.I {
				r[i] = x.prever1(m, v)
			}
			return &Lista{r}
		}
	}
	return x.prever1(m, a[0])
}
func tamanho(q *Lista) int {
	n := 0
	for _, v := range q.I {
		if l, ok := v.(*Lista); ok {
			n += tamanho(l)
		} else {
			n++
		}
	}
	return n
}
func (x *Motor) testar(m *Modelo, xs, ys []any) float64 {
	if len(xs) == 0 || len(xs) != len(ys) {
		falha(0, "", "para testar, mande os exemplos e as respostas certas, na mesma quantidade")
	}
	if m.Tipo == "number" {
		med := 0.0
		for _, y := range ys {
			med += numf(y, "cada resposta")
		}
		med /= float64(len(ys))
		e, t := 0.0, 0.0
		for i := range xs {
			y, _ := numero(ys[i])
			d := x.chances(m, xs[i])[0] - y
			e += d * d
			t += (y - med) * (y - med)
		}
		if t == 0 {
			if e < 1e-9 {
				return 1
			}
			return 0
		}
		return math.Max(0, 1-e/t)
	}
	c := 0
	for i := range xs {
		if r, _ := rotulo(ys[i]); m.Classes[maior(x.chances(m, xs[i]))] == r {
			c++
		}
	}
	return float64(c) / float64(len(xs))
}

/* ---------- textos ---------- */

var rePal = regexp.MustCompile(`[\p{L}\p{N}]+|[!?]`)
var semAcento = strings.NewReplacer("á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a", "é", "e", "ê", "e", "è", "e", "í", "i", "ì", "i", "ó", "o", "ô", "o", "õ", "o", "ò", "o", "ú", "u", "ü", "u", "ç", "c", "ñ", "n")

func palavras(s string) []string {
	return rePal.FindAllString(semAcento.Replace(strings.ToLower(s)), -1)
}

// pistas são as palavras, os começos das palavras e os pares.
func pistas(s string) []string {
	p := palavras(s)
	r := []string{}
	for i, w := range p {
		r = append(r, w)
		if q := []rune(w); len(q) > 5 {
			r = append(r, string(q[:5])+"*")
		}
		if i > 0 {
			r = append(r, p[i-1]+" "+w)
		}
	}
	return r
}

var tom = map[string]float64{}

func init() {
	for v, s := range map[float64]string{
		1:   "bom boa bons boas legal gostei gosto gostamos otimo otima feliz felizes alegre alegria bonito bonita lindo linda rapido rapida facil util recomendo satisfeito satisfeita obrigado obrigada parabens agradavel confortavel eficiente atencioso atenciosa educado melhor melhorou funciona funcionou ganhei sucesso vitoria confiavel bem carinho simpatico simpatica delicioso deliciosa gostoso gostosa caprichado valeu",
		2:   "excelente maravilhoso maravilhosa perfeito perfeita incrivel amei amo adorei adoro fantastico fantastica sensacional espetacular show top impecavel extraordinario",
		-1:  "ruim ruins mau ma feio feia triste tristeza lento lenta demora demorou demorado dificil chato chata caro cara problema problemas defeito quebrado quebrada quebrou erro errado errada falha falhou reclamacao decepcionado decepcionada decepcao insatisfeito insatisfeita cansado frio sujo suja atrasou atrasado atraso atrasada raiva medo pior perdi perda fraco fraca confuso confusa trava travou travando estragado",
		-2.: "pessimo pessima horrivel terrivel odiei odeio detestei detesto lixo nojento golpe absurdo vergonha inaceitavel desastre",
	} {
		for _, w := range strings.Fields(s) {
			tom[w] = v
		}
	}
}

var reTom = regexp.MustCompile(`[\p{L}\p{N}]+|[,.;:!?]`)

func sentimento(s string) (string, float64) {
	p := reTom.FindAllString(semAcento.Replace(strings.ToLower(s)), -1)
	n, k := 0.0, 0
	for i, w := range p {
		v, ok := tom[w]
		if !ok {
			continue
		}
		f := 1.0
		for j := i - 1; j >= max(0, i-4); j-- {
			if _, outro := tom[p[j]]; outro || strings.ContainsAny(p[j], ",.;:!?") || p[j] == "mas" {
				break
			}
			switch p[j] {
			case "nao", "nunca", "nem", "jamais", "sem":
				f *= -.8
			case "muito", "muita", "super", "demais", "bastante", "extremamente", "mais":
				f *= 1.4
			case "pouco", "meio", "quase":
				f *= .5
			}
		}
		n += v * f
		k++
	}
	if k > 0 {
		n = math.Tanh(n / 2)
	}
	switch {
	case n > .15:
		return "positivo", arred(n, 2)
	case n < -.15:
		return "negativo", arred(n, 2)
	}
	return "neutro", arred(n, 2)
}
func pesos(ts []string) ([]map[string]float64, map[string]float64) {
	idf := map[string]float64{}
	r := make([]map[string]float64, len(ts))
	for i, t := range ts {
		r[i] = map[string]float64{}
		for _, p := range pistas(t) {
			if r[i][p] == 0 {
				idf[p]++
			}
			r[i][p]++
		}
	}
	for p, n := range idf {
		idf[p] = math.Log(1+float64(len(ts))/n) + .1
	}
	return r, idf
}
func parecenca(a, b, idf map[string]float64) float64 {
	s, x, y := 0.0, 0.0, 0.0
	for p, v := range a {
		w := v * idf[p]
		x += w * w
		s += w * b[p] * idf[p]
	}
	for p, v := range b {
		y += v * idf[p] * v * idf[p]
	}
	if x == 0 || y == 0 {
		return 0
	}
	return s / math.Sqrt(x*y)
}
func textos(x *Motor, v any) []string {
	r := []string{}
	for _, i := range x.itens(v, 0) {
		r = append(r, txt(i, "cada item"))
	}
	return r
}

func (x *Motor) lerOpcoes(kw map[string]any) opcoes {
	o := opcoes{}
	for _, n := range ordemNomes(kw) {
		v := kw[n]
		switch n {
		case "layers":
			o.temOc = true
			q := []any{v}
			if l, ok := v.(*Lista); ok {
				q = l.I
			}
			for _, i := range q {
				k := inteiro(i, "cada camada")
				if k < 1 || k > 2000 {
					falha(0, "", "cada camada precisa ter de 1 a 2000 neurônios")
				}
				o.ocultas = append(o.ocultas, k)
			}
		case "epochs":
			if o.epocas = inteiro(v, "epochs"); o.epocas < 1 {
				falha(0, "", "epochs precisa ser 1 ou mais")
			}
		case "rate":
			if o.passo = numf(v, "rate"); o.passo <= 0 {
				falha(0, "", "rate precisa ser maior que zero")
			}
		case "test":
			if o.teste = numf(v, "test"); o.teste < 0 || o.teste >= 1 {
				falha(0, "Exemplo: test 0.2 separa 20% para o teste.", "test precisa ficar entre 0 e 1")
			}
		case "show":
			o.mostra = verdade(v)
		case "choose":
			o.classe = verdade(v)
		case "name":
			o.nome = Texto(v)
		default:
			falha(0, "As opções são: learn, layers, epochs, rate, test, show, choose e name.", "não conheço a opção %q", n)
		}
	}
	return o
}

func (x *Motor) abrirModelo(n string) *Modelo {
	m := &Modelo{}
	if err := json.Unmarshal(x.ler(n), m); err != nil || m.Versao != 1 || !map[string]bool{"number": true, "class": true, "text": true}[m.Tipo] {
		falha(0, "", "%q não é uma IA salva pela Aiba", n)
	}
	k := m.N
	for _, c := range m.Redes {
		if c == nil || c.N != k || len(c.W) != c.M {
			falha(0, "", "a IA de %q está estragada", n)
		}
		for _, w := range c.W {
			if len(w) != c.N+1 {
				falha(0, "", "a IA de %q está estragada", n)
			}
		}
		k = c.M
	}
	if m.Tipo != "text" && (len(m.Redes) == 0 || len(m.Med) != m.N || len(m.Des) != m.N || (m.Tipo == "class" && k != len(m.Classes))) || m.Tipo == "text" && (len(m.Docs) != len(m.Classes) || len(m.Tot) != len(m.Classes)) {
		falha(0, "", "a IA de %q está estragada", n)
	}
	for _, v := range m.Voc {
		if len(v) != len(m.Classes) {
			falha(0, "", "a IA de %q está estragada", n)
		}
	}
	return m
}

func iniciarIA(add func(string, int, int, fEmb), met func(string, string, int, int, fEmb)) {
	mod := func(v any) *Modelo {
		m, ok := v.(*Modelo)
		if !ok {
			falha(0, "Crie uma com ai_train ou com um bloco ai Nome { ... }.", "esperava uma IA treinada, não %s", tipoDe(v))
		}
		return m
	}
	add("ai_train", 2, 2, func(x *Motor, a []any, kw map[string]any) any {
		return x.treinar(x.itens(a[0], 0), x.itens(a[1], 0), x.lerOpcoes(kw))
	})
	pr := func(x *Motor, a []any, _ map[string]any) any { return x.prever(mod(a[0]), a[1:], 0) }
	ch := func(x *Motor, a []any, _ map[string]any) any {
		m := mod(a[0])
		if m.Tipo == "number" {
			falha(0, "", "esta IA prevê números, então não tem chances")
		}
		d := NovoDict()
		p := x.chances(m, a[1])
		o := make([]int, len(p))
		for i := range o {
			o[i] = i
		}
		sort.SliceStable(o, func(i, j int) bool { return p[o[i]] > p[o[j]] })
		for _, i := range o {
			d.Põe(m.classe(i), arred(p[i], 4))
		}
		return d
	}
	te := func(x *Motor, a []any, _ map[string]any) any {
		return x.testar(mod(a[0]), x.itens(a[1], 0), x.itens(a[2], 0))
	}
	sa := func(x *Motor, a []any, _ map[string]any) any {
		b, _ := json.Marshal(mod(a[0]))
		x.gravar(txt(a[1], "o nome do arquivo"), b)
		return nil
	}
	add("ai_predict", 2, -1, pr)
	add("ai_chances", 2, 2, ch)
	add("ai_test", 3, 3, te)
	add("save_model", 2, 2, sa)
	add("load_model", 1, 1, func(x *Motor, a []any, _ map[string]any) any { return x.abrirModelo(txt(a[0], "o nome do arquivo")) })
	met("ai_model", "predict", 1, -1, pr)
	met("ai_model", "chances", 1, 1, ch)
	met("ai_model", "test", 2, 2, te)
	met("ai_model", "save", 1, 1, sa)

	add("ai_split", 2, 3, func(x *Motor, a []any, kw map[string]any) any {
		xs, ys := x.itens(a[0], 0), x.itens(a[1], 0)
		f := numf(opc(a, 2, kw, "test", .2), "a parte do teste")
		n := int(math.Round(float64(len(xs)) * f))
		if len(xs) != len(ys) || n < 1 || n >= len(xs) {
			falha(0, "", "não dá para separar %d exemplos e %d respostas assim", len(xs), len(ys))
		}
		r := [4]*Lista{{}, {}, {}, {}}
		for i, j := range rand.New(rand.NewSource(7)).Perm(len(xs)) {
			k := 0
			if i < n {
				k = 2
			}
			r[k].I = append(r[k].I, xs[j])
			r[k+1].I = append(r[k+1].I, ys[j])
		}
		return &Tupla{[]any{r[0], r[1], r[2], r[3]}}
	})
	add("ai_group", 2, 2, func(x *Motor, a []any, _ map[string]any) any {
		is := x.itens(a[0], 0)
		k := inteiro(a[1], "a quantidade de grupos")
		if k < 1 || k > len(is) {
			falha(0, "", "não dá para fazer %d grupos com %d itens", k, len(is))
		}
		m := &Modelo{}
		X := make([][]float64, len(is))
		for i := range is {
			X[i] = x.linha(is[i])
			if len(X[i]) != len(X[0]) {
				falha(0, "", "o item %d tem tamanho diferente do primeiro", i+1)
			}
		}
		for j := range X[0] {
			c := make([]float64, len(X))
			for i := range X {
				c[i] = X[i][j]
			}
			p, q := mediaDesvio(c)
			m.Med, m.Des = append(m.Med, p), append(m.Des, q)
		}
		for i := range X {
			X[i] = m.normal(X[i])
		}
		g := agrupar(X, k)
		r := make([]any, len(g))
		for i := range g {
			r[i] = int64(g[i])
		}
		return &Lista{r}
	})
	add("nlp_tokenize", 1, 1, func(x *Motor, a []any, _ map[string]any) any {
		r := []any{}
		for _, p := range regexp.MustCompile(`[\p{L}\p{N}]+|[^\s\p{L}\p{N}]`).FindAllString(txt(a[0], "o texto"), -1) {
			r = append(r, p)
		}
		return &Lista{r}
	})
	add("nlp_sentiment", 1, 1, func(x *Motor, a []any, _ map[string]any) any {
		s, n := sentimento(txt(a[0], "o texto"))
		d := NovoDict()
		d.Põe("sentimento", s)
		d.Põe("nota", n)
		return d
	})
	add("nlp_similar", 2, 2, func(x *Motor, a []any, _ map[string]any) any {
		w, idf := pesos([]string{txt(a[0], "o texto"), txt(a[1], "o texto")})
		return arred(parecenca(w[0], w[1], idf), 4)
	})
	add("ai_search", 2, 3, func(x *Motor, a []any, kw map[string]any) any {
		q := txt(a[0], "a pergunta")
		ts := textos(x, a[1])
		if len(ts) == 0 {
			falha(0, "", "a lista de textos está vazia")
		}
		w, idf := pesos(append(ts, q))
		type ac struct {
			i int
			n float64
		}
		r := []ac{}
		for i := range ts {
			r = append(r, ac{i, parecenca(w[len(ts)], w[i], idf)})
		}
		sort.SliceStable(r, func(i, j int) bool { return r[i].n > r[j].n })
		if v := opc(a, 2, kw, "top", nil); v != nil {
			o := []any{}
			for _, p := range r[:max(0, min(len(r), inteiro(v, "a quantidade")))] {
				o = append(o, a[1].(*Lista).I[p.i])
			}
			return &Lista{o}
		}
		if r[0].n == 0 {
			return nil
		}
		return ts[r[0].i]
	})
	add("nlp_generate_text", 1, 3, func(x *Motor, a []any, kw map[string]any) any {
		s := ""
		if l, ok := a[0].(*Lista); ok {
			s = strings.Join(textos(x, l), "\n")
		} else {
			s = txt(a[0], "o texto para aprender")
		}
		ini := txt(opc(a, 1, kw, "start", ""), "o começo")
		n := inteiro(opc(a, 2, kw, "words", int64(30)), "a quantidade de palavras")
		if len(strings.Fields(s)) < 4 {
			falha(0, "Quanto mais texto, melhor.", "o texto é curto demais para aprender")
		}
		return gerar(x, s, ini, max(1, min(n, 2000)))
	})
	add("image_read", 1, 2, func(x *Motor, a []any, kw map[string]any) any {
		n := txt(a[0], "o nome da imagem")
		l := inteiro(opc(a, 1, kw, "size", int64(16)), "o tamanho")
		if l < 2 || l > 128 {
			falha(0, "", "o tamanho vai de 2 a 128")
		}
		b := x.ler(n)
		if c, _, err := image.DecodeConfig(bytes.NewReader(b)); err != nil || c.Width*c.Height > 60e6 {
			falha(0, "Use uma imagem PNG, JPG ou GIF.", "não consegui abrir a imagem %q", n)
		}
		im, _, err := image.Decode(bytes.NewReader(b))
		if err != nil {
			falha(0, "Use uma imagem PNG, JPG ou GIF.", "não consegui abrir a imagem %q", n)
		}
		r := im.Bounds()
		o := make([]any, 0, l*l)
		for y := 0; y < l; y++ {
			for c := 0; c < l; c++ {
				x0, x1 := r.Min.X+c*r.Dx()/l, r.Min.X+max((c+1)*r.Dx()/l, c*r.Dx()/l+1)
				y0, y1 := r.Min.Y+y*r.Dy()/l, r.Min.Y+max((y+1)*r.Dy()/l, y*r.Dy()/l+1)
				s, k := 0.0, 0.0
				for j := y0; j < y1 && j < r.Max.Y; j += max(1, (y1-y0)/8) {
					for i := x0; i < x1 && i < r.Max.X; i += max(1, (x1-x0)/8) {
						p, q, t, al := im.At(i, j).RGBA()
						s += (.299*float64(p) + .587*float64(q) + .114*float64(t) + float64(0xffff-al)) / 0xffff
						k++
					}
				}
				o = append(o, arred(math.Min(1, s/math.Max(k, 1)), 4))
			}
		}
		return &Lista{o}
	})
	add("ai_ask", 1, 2, func(x *Motor, a []any, kw map[string]any) any {
		if x.Amb.Pede == nil || x.Amb.Var == nil {
			falha(0, "Baixe a Aiba no computador para usar.", "o ai_ask não funciona no navegador")
		}
		ck := x.Amb.Var("AIBA_AI_KEY")
		if ck == "" {
			falha(0, "Crie a variável de ambiente AIBA_AI_KEY com a sua chave. Não escreva a chave no programa.", "o ai_ask precisa da chave de um serviço de IA")
		}
		u := x.Amb.Var("AIBA_AI_URL")
		if u == "" {
			u = "https://openrouter.ai/api/v1"
		}
		mo := x.Amb.Var("AIBA_AI_MODEL")
		if mo == "" {
			falha(0, "Crie a variável de ambiente AIBA_AI_MODEL com o nome do modelo do seu serviço.", "falta dizer qual modelo de IA usar")
		}
		ms := []map[string]string{}
		if c := opc(a, 1, kw, "role", nil); c != nil {
			ms = append(ms, map[string]string{"role": "system", "content": txt(c, "a instrução")})
		}
		ms = append(ms, map[string]string{"role": "user", "content": x.texto(a[0], 0)})
		b, _ := json.Marshal(map[string]any{"model": mo, "messages": ms})
		st, r, err := x.Amb.Pede(strings.TrimSuffix(u, "/")+"/chat/completions", ck, b)
		if err != nil {
			falha(0, "Confira a internet.", "não consegui falar com o serviço de IA")
		}
		var o struct {
			Choices []struct{ Message struct{ Content string } }
		}
		if st != 200 || json.Unmarshal(r, &o) != nil || len(o.Choices) == 0 {
			falha(0, "Confira a chave, o modelo e o saldo.", "o serviço de IA recusou o pedido (código %d)", st)
		}
		return o.Choices[0].Message.Content
	})
	for _, n := range strings.Fields("vision_detect multimodal_analyze generate_image train_distributed execute_remote async_execute plugin_load debug_step") {
		add(n, 0, -1, func(*Motor, []any, map[string]any) any {
			falha(0, "Veja no guia o que a Aiba já faz.", "%s ainda não existe nesta versão", n)
			return nil
		})
	}
}

func agrupar(X [][]float64, k int) []int {
	d2 := func(a, b []float64) float64 {
		s := 0.0
		for i := range a {
			s += (a[i] - b[i]) * (a[i] - b[i])
		}
		return s
	}
	r := rand.New(rand.NewSource(42))
	var mel []int
	mv := math.Inf(1)
	for tent := 0; tent < 8; tent++ {
		C := [][]float64{X[r.Intn(len(X))]}
		for len(C) < k {
			ds := make([]float64, len(X))
			s := 0.0
			for i := range X {
				ds[i] = math.Inf(1)
				for _, c := range C {
					ds[i] = math.Min(ds[i], d2(X[i], c))
				}
				s += ds[i]
			}
			t, j := r.Float64()*s, 0
			for j < len(X)-1 && t > ds[j] {
				t -= ds[j]
				j++
			}
			C = append(C, X[j])
		}
		g := make([]int, len(X))
		tot := 0.0
		for it := 0; it < 60; it++ {
			mudou := false
			tot = 0
			for i := range X {
				b, bd := 0, math.Inf(1)
				for j, c := range C {
					if d := d2(X[i], c); d < bd {
						b, bd = j, d
					}
				}
				mudou = mudou || g[i] != b
				g[i] = b
				tot += bd
			}
			if !mudou && it > 0 {
				break
			}
			S := make([][]float64, k)
			n := make([]float64, k)
			for i := range X {
				if S[g[i]] == nil {
					S[g[i]] = make([]float64, len(X[0]))
				}
				for j, v := range X[i] {
					S[g[i]][j] += v
				}
				n[g[i]]++
			}
			for j := range C {
				if n[j] > 0 {
					for q := range S[j] {
						S[j][q] /= n[j]
					}
					C[j] = S[j]
				}
			}
		}
		if tot < mv {
			mv = tot
			mel = g
		}
	}
	// o grupo do primeiro item é sempre o 0
	nv := map[int]int{}
	for i, v := range mel {
		if _, ok := nv[v]; !ok {
			nv[v] = len(nv)
		}
		mel[i] = nv[v]
	}
	return mel
}

// gerar aprende quais palavras vêm depois de quais, e escreve um texto novo parecido.
func gerar(x *Motor, s, ini string, n int) string {
	p := strings.Fields(s)
	um, dois := map[string][]string{}, map[string][]string{}
	for i := range p {
		if i+1 < len(p) {
			um[strings.ToLower(p[i])] = append(um[strings.ToLower(p[i])], p[i+1])
		}
		if i+2 < len(p) {
			k := strings.ToLower(p[i] + " " + p[i+1])
			dois[k] = append(dois[k], p[i+2])
		}
	}
	r := x.sorte.r
	o := strings.Fields(ini)
	if len(o) == 0 {
		com := []string{p[0]}
		for i := 1; i < len(p); i++ {
			if strings.ContainsAny(p[i-1][len(p[i-1])-1:], ".!?") {
				com = append(com, p[i])
			}
		}
		o = []string{com[r.Intn(len(com))]}
	}
	for len(o) < n {
		u := strings.ToLower(o[len(o)-1])
		var q []string
		if len(o) > 1 {
			q = dois[strings.ToLower(o[len(o)-2])+" "+u]
		}
		if len(q) == 0 || r.Float64() < .15 {
			if t := um[u]; len(t) > 0 {
				q = t
			}
		}
		if len(q) == 0 {
			if len(o) > 5 {
				break
			}
			q = p
		}
		o = append(o, q[r.Intn(len(q))])
	}
	return strings.Join(o, " ")
}
