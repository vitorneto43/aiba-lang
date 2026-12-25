package motor

// Ponte com o Python: import python.numpy as np
// O Python roda ao lado, e os dois conversam por mensagens. Valores simples são copiados; o resto fica no Python e a Aiba guarda só o endereço.

import (
	"encoding/base64"
	"encoding/json"
	"math"
	"math/big"
	"runtime"
	"strings"
	"sync"
)

// Ponte é a ligação com um Python aberto.
type Ponte interface {
	Manda(b []byte) error
	Recebe() ([]byte, error)
	Mata()
}

// PyObj é algo que vive no Python: um módulo, uma função, uma tabela.
type PyObj struct {
	id     int64
	tipo   string
	chamar bool // dá para chamar como função
	c      *python
}

type python struct {
	p     Ponte
	mu    sync.Mutex
	lixo  []int64
	funcs []any
}
type msgPy struct {
	Ok     bool            `json:"ok"`
	V      json.RawMessage `json:"v"`
	Erro   string          `json:"erro"`
	Falta  string          `json:"falta"`
	Saida  *string         `json:"saida"`
	Imagem string          `json:"imagem"`
	Chama  *int            `json:"chama"`
	A      json.RawMessage `json:"a"`
}

func (x *Motor) python() *python {
	if x.py == nil {
		if x.Amb.Python == nil {
			falha(0, "Baixe o Macaco ou a Aiba no computador: www.veigasoftwares.com.br/ide", "as bibliotecas do Python não funcionam no navegador")
		}
		p, err := x.Amb.Python()
		if err != nil {
			falha(0, "Instale o Python em python.org e tente de novo.", "%v", err)
		}
		x.muPy.Lock()
		x.py = &python{p: p}
		x.muPy.Unlock()
	}
	return x.py
}

// Fechar encerra o Python, se foi usado.
func (x *Motor) Fechar() {
	x.muPy.Lock()
	defer x.muPy.Unlock()
	if x.py != nil {
		x.py.p.Mata()
		x.py = nil
	}
}

func (x *Motor) pedePy(op string, a ...any) any {
	c := x.python()
	c.mu.Lock()
	lixo := c.lixo
	c.lixo = nil
	c.mu.Unlock()
	args := make([]any, len(a))
	for i := range a {
		args[i] = c.vai(a[i], 0)
	}
	b, err := json.Marshal(map[string]any{"op": op, "a": args, "lixo": lixo})
	if err == nil {
		err = c.p.Manda(b)
	}
	for err == nil {
		var r []byte
		if r, err = c.p.Recebe(); err != nil {
			break
		}
		m := msgPy{}
		if e := json.Unmarshal(r, &m); e != nil {
			falha(0, "", "não entendi a resposta do Python")
		}
		switch {
		case m.Saida != nil:
			x.Amb.Escreve(*m.Saida)
		case m.Imagem != "":
			if b, e := base64.StdEncoding.DecodeString(m.Imagem); e == nil && x.Amb.Imagem != nil {
				x.Amb.Imagem(b)
			}
		case m.Chama != nil:
			c.p.Manda(x.devolve(c, *m.Chama, m.A))
		case m.Falta != "":
			falha(0, "Instale com: aiba python instalar "+m.Falta, "a biblioteca %q do Python não está instalada", m.Falta)
		case m.Erro != "":
			falha(0, "", "o Python reclamou: %s", m.Erro)
		default:
			return x.vemPy(c, m.V)
		}
	}
	x.confere()
	falha(0, "O programa pode ter usado memória demais.", "o Python fechou no meio do trabalho")
	return nil
}

// devolve atende quando o Python chama uma função feita em Aiba.
func (x *Motor) devolve(c *python, i int, a json.RawMessage) (r []byte) {
	defer func() {
		if q := recover(); q != nil {
			e, ok := q.(*Erro)
			if !ok {
				panic(q)
			}
			r, _ = json.Marshal(map[string]any{"erro": e.Msg})
		}
	}()
	l := x.vemPy(c, a).(*Lista)
	v := x.chamar(c.funcs[i], l.I, nil, 0)
	r, _ = json.Marshal(map[string]any{"v": c.vai(v, 0)})
	return
}

func (c *python) vai(v any, n int) any {
	if n > 60 {
		falha(0, "", "este valor é fundo demais para mandar ao Python")
	}
	lista := func(is []any) []any {
		r := make([]any, len(is))
		for i := range is {
			r[i] = c.vai(is[i], n+1)
		}
		return r
	}
	switch q := v.(type) {
	case nil, bool, string, int64, int:
		return q
	case float64:
		if math.IsNaN(q) || math.IsInf(q, 0) {
			return map[string]any{"$n": textoFloat(q)}
		}
		if q == math.Trunc(q) {
			return map[string]any{"$n": textoFloat(q)} // 2.0 continua sendo 2.0
		}
		return q
	case *big.Int:
		return map[string]any{"$i": q.String()}
	case faixa:
		return map[string]any{"$r": []int64{q.a, q.b, q.p}}
	case *Lista:
		return lista(q.I)
	case *Tupla:
		return map[string]any{"$t": lista(q.I)}
	case *Dict:
		r := make([]any, len(q.ch))
		for i := range q.ch {
			r[i] = []any{c.vai(q.ch[i], n+1), c.vai(q.va[i], n+1)}
		}
		return map[string]any{"$d": r}
	case map[string]any:
		r := map[string]any{}
		for k, w := range q {
			r[k] = c.vai(w, n+1)
		}
		return map[string]any{"$k": r}
	case *PyObj:
		if q.c != c {
			falha(0, "", "este valor é de um Python que já fechou")
		}
		return map[string]any{"$o": q.id}
	case *Funcao, *Metodo, *Embutida, *Classe, *Modelo:
		for i, f := range c.funcs {
			if f == v {
				return map[string]any{"$f": i}
			}
		}
		c.funcs = append(c.funcs, v)
		return map[string]any{"$f": len(c.funcs) - 1}
	}
	falha(0, "", "não dá para mandar %s para o Python", tipoDe(v))
	return nil
}

func (x *Motor) vemPy(c *python, b json.RawMessage) any {
	d := json.NewDecoder(strings.NewReader(string(b)))
	d.UseNumber()
	var v any
	if d.Decode(&v) != nil {
		return nil
	}
	return c.vem(v)
}
func (c *python) vem(v any) any {
	switch q := v.(type) {
	case json.Number:
		if n, err := q.Int64(); err == nil {
			return n
		}
		f, _ := q.Float64()
		return f
	case []any:
		r := make([]any, len(q))
		for i := range q {
			r[i] = c.vem(q[i])
		}
		return &Lista{r}
	case map[string]any:
		if s, ok := q["$n"].(string); ok {
			switch s {
			case "inf":
				return math.Inf(1)
			case "-inf":
				return math.Inf(-1)
			case "nan":
				return math.NaN()
			}
			return paraFloat(s)
		}
		if s, ok := q["$i"].(string); ok {
			return paraInt(s)
		}
		if l, ok := q["$t"].([]any); ok {
			return &Tupla{c.vem(l).(*Lista).I}
		}
		if l, ok := q["$d"].([]any); ok {
			r := NovoDict()
			for _, p := range l {
				k := p.([]any)
				r.Põe(c.vem(k[0]), c.vem(k[1]))
			}
			return r
		}
		if n, ok := q["$o"].(json.Number); ok {
			id, _ := n.Int64()
			t, _ := q["t"].(string)
			ch, _ := q["c"].(bool)
			o := &PyObj{id, t, ch, c}
			runtime.SetFinalizer(o, func(o *PyObj) {
				c.mu.Lock()
				c.lixo = append(c.lixo, o.id)
				c.mu.Unlock()
			})
			return o
		}
	}
	return v
}

// PonteCodigo é a parte que roda dentro do Python.
const PonteCodigo = `
import sys, os, json, io, base64, importlib, operator
sai = os.fdopen(os.dup(1), 'w', encoding='utf-8', newline='\n'); os.dup2(2, 1)
entra = io.TextIOWrapper(os.fdopen(os.dup(0), 'rb'), encoding='utf-8', newline='\n')
os.environ.setdefault('MPLBACKEND', 'Agg')
sys.path.insert(0, os.getcwd())
def manda(o): sai.write(json.dumps(o)); sai.write('\n'); sai.flush()
class Saida(io.TextIOBase):
    encoding = 'utf-8'
    def writable(s): return True
    def isatty(s): return False
    def write(s, t):
        if t: manda({'saida': str(t)})
        return len(t)
sys.stdout = Saida(); sys.stdin = io.StringIO('')
objs = {}; prox = 0
class Funcao:
    def __init__(s, i): s.i = i; s.__name__ = 'aiba'
    def __call__(s, *a):
        manda({'chama': s.i, 'a': [vai(x) for x in a]})
        r = json.loads(entra.readline())
        if 'erro' in r: raise RuntimeError(r['erro'])
        return vem(r['v'])
def simples(v, n=0):
    t = type(v)
    if v is None or t in (bool, int, float, str): return 1
    if n > 40: return 1 << 40
    if t in (list, tuple): 
        if len(v) > 100000: return 1 << 40
        s = 1
        for x in v:
            s += simples(x, n + 1)
            if s > 200000: return s
        return s
    if t is dict:
        if len(v) > 100000: return 1 << 40
        s = 1
        for k, x in v.items():
            if type(k) not in (bool, int, float, str, type(None)): return 1 << 40
            s += simples(x, n + 1)
            if s > 200000: return s
        return s
    return 1 << 40
def copia(v):
    t = type(v)
    if t is float and (v != v or v in (float('inf'), float('-inf')) or v == int(v)): return {'$n': repr(v)}
    if t is int and not -2**63 <= v < 2**63: return {'$i': str(v)}
    if t is list: return [copia(x) for x in v]
    if t is tuple: return {'$t': [copia(x) for x in v]}
    if t is dict: return {'$d': [[copia(k), copia(x)] for k, x in v.items()]}
    return v
def vai(v):
    global prox
    np = sys.modules.get('numpy')
    if np is not None and isinstance(v, np.generic):
        try: v = v.item()
        except Exception: pass
    if simples(v) <= 200000: return copia(v)
    prox += 1; objs[prox] = v
    return {'$o': prox, 't': type(v).__name__, 'c': callable(v)}
def vem(v):
    if isinstance(v, list): return [vem(x) for x in v]
    if isinstance(v, dict):
        k, x = next(iter(v.items()))
        if k == '$o': return objs[x]
        if k == '$n': return float(x)
        if k == '$i': return int(x)
        if k == '$r': return range(*x)
        if k == '$t': return tuple(vem(y) for y in x)
        if k == '$d': return {vem(a): vem(b) for a, b in x}
        if k == '$k': return {a: vem(b) for a, b in x.items()}
        if k == '$f': return Funcao(x)
    return v
def figura(*a, **k):
    import matplotlib.pyplot as plt
    for n in plt.get_fignums():
        b = io.BytesIO(); plt.figure(n).savefig(b, format='png', dpi=110, bbox_inches='tight'); manda({'imagem': base64.b64encode(b.getvalue()).decode()})
    plt.close('all')
def importa(n):
    m = importlib.import_module(n)
    p = sys.modules.get('matplotlib.pyplot')
    if p is not None: p.show = figura
    return m
def de(n, a):
    m = importa(n)
    try: return getattr(m, a)
    except AttributeError:
        try: return importa(n + '.' + a)
        except ModuleNotFoundError: raise ImportError('o módulo ' + n + ' não tem ' + a)
def fatia(o, a, b, c): return o[slice(a, b, c)]
def nada(o, k, v): o[k] = v
OPS = {'importa': importa, 'de': de, 'attr': getattr, 'poeattr': setattr, 'item': operator.getitem, 'poeitem': nada, 'fatia': fatia, 'tiraitem': operator.delitem,
 'chama': lambda f, a, k: f(*a, **(k or {})), 'len': len, 'texto': str, 'bool': bool, 'int': int, 'float': float, 'contem': lambda o, v: v in o, 'iter': iter,
 '+': operator.add, '-': operator.sub, '*': operator.mul, '/': operator.truediv, '//': operator.floordiv, '%': operator.mod, '**': operator.pow,
 '==': operator.eq, '!=': operator.ne, '<': operator.lt, '>': operator.gt, '<=': operator.le, '>=': operator.ge, 'neg': operator.neg, 'lista': list}
def prox500(it):
    r = []
    for x in it:
        r.append(x)
        if len(r) >= 500: break
    return r
for l in entra:
    d = json.loads(l)
    for i in d.get('lixo') or []: objs.pop(i, None)
    try:
        a = [vem(x) for x in d['a']]
        if d['op'] == 'prox': r = [vai(x) for x in prox500(a[0])]
        else: r = vai(OPS[d['op']](*a))
        manda({'ok': True, 'v': r})
    except ModuleNotFoundError as e:
        n = (e.name or '').split('.')[0]
        manda({'falta': {'sklearn': 'scikit-learn', 'cv2': 'opencv-python', 'PIL': 'pillow', 'bs4': 'beautifulsoup4', 'yaml': 'pyyaml'}.get(n, n)} if d['op'] in ('importa', 'de') else {'erro': 'ModuleNotFoundError: ' + str(e)})
    except BaseException as e:
        manda({'erro': type(e).__name__ + ': ' + str(e)[:1500]})
`
