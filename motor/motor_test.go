package motor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func roda(t *testing.T, cod string, entrada ...string) (string, error) {
	t.Helper()
	var b strings.Builder
	arqs := map[string][]byte{"util.aiba": []byte("def dobro x { return x * 2 }\ntaxa = 5"), "pasta/cont.aiba": []byte("def dobro x { return x * 2 }"), "bot.aiba": []byte("class Bot {\n def fala x { return \"eco \" + x }\n}"), "pacotes/som/som.aiba": []byte("from auxiliar import oi\ndef fala { return oi() }"), "pacotes/som/auxiliar.aiba": []byte("def oi { return \"oi\" }"), "ruim.aiba": []byte("a = 1\nb = a / 0")}
	m := Novo(Ambiente{
		Escreve: func(s string) { b.WriteString(s) },
		Le: func(p string) (string, bool) {
			b.WriteString(p)
			if len(entrada) == 0 {
				return "", false
			}
			s := entrada[0]
			entrada = entrada[1:]
			return s, true
		},
		Abre: func(n string) ([]byte, error) {
			if q, ok := arqs[n]; ok {
				return q, nil
			}
			return nil, os.ErrNotExist
		},
		Grava: func(n string, q []byte) error { arqs[n] = q; return nil },
	})
	err := m.Rodar(cod, "x.aiba")
	return b.String(), err
}

func TestSaidas(t *testing.T) {
	for _, c := range [][2]string{
		{"class Pessoa {\n    def __init__ nome idade {\n        self.nome = nome\n        self.idade = idade\n    }\n\n    def saudacao {\n        return \"Olá, eu sou \" + self.nome\n    }\n}\n\npessoa1 = Pessoa \"AIBA\" 1\nprint pessoa1.saudacao", "Olá, eu sou AIBA\n"},
		{"def soma a b {\n return a + b\n}\nprint soma 2 3\nprint soma(2, 3) + 1\nprint (soma 2 3) * 2\nprint(soma(1,2), \"x\")\nx = soma 1 2\nprint x", "5\n6\n10\n3 x\n3\n"},
		{"def fat n { return 1 if n < 2 else n * fat(n - 1) }\nprint fat 30", "265252859812191058636308480000000\n"},
		{"x = 5\nif x > 3 {\n print \"a\"\n}\nelse {\n print \"b\"\n}\nif x == 1 { print 1 } elif x == 5 { print 5 } else { print 0 }", "a\n5\n"},
		{"for i in range 3 { print i, end=\" \" }\nprint \"\"\nfor i in range 1 10 3 { print i }\ni = 0\nwhile True { i += 1\n if i == 2 { continue }\n if i > 3 { break }\n print i }", "0 1 2 \n1\n4\n7\n1\n3\n"},
		{"l = [3, 1, 2]\nl.append 9\nl.sort\nprint l l[0] l[-1] l[1:3] l[::-1]\nprint len l\nprint (len l) + 1", "[1, 2, 3, 9] 1 9 [2, 3] [9, 3, 2, 1]\n4\n5\n"},
		{"d = {\"a\": 1,\n \"b\": [1, 2]}\nd[\"c\"] = {\"x\": None}\nprint d\nfor k, v in d.items() { print k v }\nprint \"a\" in d, \"z\" not in d\nprint d.get \"z\" 7", "{'a': 1, 'b': [1, 2], 'c': {'x': None}}\na 1\nb [1, 2]\nc {'x': None}\nTrue True\n7\n"},
		{"n = \"Vitor\"\np = 1234.5\nprint f\"Oi {n.upper()}! {p:,.2f} {3:>4} {n[0]} {{ok}} {'a' + 'b'}\"", "Oi VITOR! 1,234.50    3 V {ok} ab\n"},
		{"print 7 // 2, -7 // 2, -7 % 3, 2 ** 10, 7 / 2, 4 / 2, 0.1 + 0.2, 1e20, -2 ** 2", "3 -4 2 1024 3.5 2.0 0.30000000000000004 1e+20 -4\n"},
		{"print 9223372036854775807 + 1\nprint 2 ** 100", "9223372036854775808\n1267650600228229401496703205376\n"},
		{"print [x * 2 for x in range(5) if x % 2 == 0]\nprint {k: k * k for k in [1, 2]}\nprint sum(x for x in [1, 2])", "[0, 4, 8]\n{1: 1, 2: 4}\n3\n"},
		{"class A {\n def __init__ n { self.n = n }\n def diz { return \"A\" + str(self.n) }\n def mais k { return self.n + k }\n}\nclass B(A) {\n def __init__ n { super().__init__(n * 2) }\n def diz { return \"B\" + super().diz() }\n def __str__ { return \"eu\" }\n}\nb = B 4\nprint b.diz\nprint b.mais 3\nprint b\nprint isinstance b A", "BA8\n11\neu\nTrue\n"},
		{"try { x = 1 / 0 } except e { print \"erro:\" e } finally { print \"fim\" }\ntry { raise \"opa\" } except Exception as e { print e }", "erro: não existe divisão por zero\nfim\nopa\n"},
		{"def cont {\n n = 0\n def mais {\n  nonlocal n\n  n += 1\n  return n\n }\n return mais\n}\nc = cont()\nc()\nprint c()", "2\n"},
		{"a, b = 1, 2\na, b = b, a\nprint a b\n(x, y) = (5, 6)\nprint x + y\nt = 1,\nprint t", "2 1\n11\n(1,)\n"},
		{"import math\nfrom math import sqrt, pi as p\nprint math.sqrt 16\nprint sqrt 9\nprint round p 2\nprint math.floor 2.7", "4.0\n3.0\n3.14\n2\n"},
		{"import util\nfrom util import dobro\nprint util.dobro 4\nprint dobro 5\nprint util.taxa", "8\n10\n5\n"},
		{"from pasta.cont import dobro\nprint dobro 21", "42\n"},
		{"from bot import Bot\nb = Bot()\nprint b.fala \"a\"\nx = b.fala \"b\"\nprint x, b.fala \"c\", 1", "eco a\neco b eco c 1\n"},
		{"import som\nprint som.fala", "oi\n"},
		{"f = lambda x, y=2: x * y\nprint f 4\nprint f(4, 3)\nprint sorted([\"bb\", \"a\"], key=lambda s: len(s))\nprint map (lambda x: x + 1) [1, 2]", "8\n12\n['a', 'bb']\n[2, 3]\n"},
		{"def f a, b=2, *r { return [a, b, r] }\nprint f 1\nprint f 1 3 4 5\nprint f(1, b=9)", "[1, 2, []]\n[1, 3, [4, 5]]\n[1, 9, []]\n"},
		{"s = \"Olá Mundo\"\nprint s.lower() s.upper s.replace(\"Olá\", \"Oi\") s.split() \",\".join([\"a\", \"b\"])\nprint s.split \" \"\nprint s[0:3] len(s)", "olá mundo OLÁ MUNDO Oi Mundo ['Olá', 'Mundo'] a,b\n['Olá', 'Mundo']\nOlá 9\n"},
		{"x = \"\"\"a\nb\"\"\"\nprint x # comentário\nprint 'it\\'s' \"tab\\tx\"", "a\nb\nit's tab\tx\n"},
		{"print 1 < 2 < 3, not True or False, None is None, 1 is not None\nif not [] { print \"vazia\" }", "True False True True\nvazia\n"},
		{"def oi { print \"oi\" }\noi\noi()\nprint -5\nprint abs -5\nprint abs(-5)", "oi\noi\n-5\n5\n5\n"},
		{"def dobro x { return x * 2 }\nprint map dobro [1, 2]\nprint map str [1, 2]\nprint int \"3\" + \"4\"", "[2, 4]\n['1', '2']\n34\n"},
		{"import json\nx = json.loads '{\"a\": [1, 2.5, null, true]}'\nprint x\nprint json.dumps x", "{'a': [1, 2.5, None, True]}\n{\"a\": [1, 2.5, null, true]}\n"},
		{"m = [[1, 2], [3, 4]]\nm[1][0] = 9\nprint m[1][0] m\ndel m[0]\nprint m", "9 [[1, 2], [9, 4]]\n[[9, 4]]\n"},
		{"def f x { return x }\nprint f [1, 2]\nprint f(\n 3\n)\nprint f \"a\" + \"b\"", "[1, 2]\n3\nab\n"},
		{"l = read_csv \"a;b\\n1,5;x\\n2;y\"\nprint l\nprint column l \"a\"", "[{'a': 1.5, 'b': 'x'}, {'a': 2, 'b': 'y'}]\n[1.5, 2]\n"},
		{"len = 4\nprint len\nx = 3; y = 4; print x * y", "4\n12\n"},
		{"for i in range(2) {\n for j in range(2) {\n  if j == 1 { break }\n  print i j\n }\n}", "0 0\n1 0\n"},
	} {
		s, err := roda(t, c[0])
		if err != nil || s != c[1] {
			t.Errorf("programa:\n%s\nsaiu %q\nera  %q\nerro %v", c[0], s, c[1], err)
		}
	}
}

func TestErros(t *testing.T) {
	for _, c := range [][3]string{
		{"x = 1\nprint idad", "linha 2", "não conheço o nome \"idad\""},
		{"idade = 3\nprint idad", "linha 2", "Você quis dizer idade?"},
		{"print \"a\" + 1", "linha 1", "str("},
		{"if 1 = 2 { }", "linha 1", "=="},
		{"if 1 == 1:\n print 2", "linha 1", "{"},
		{"def f a {\n return a\n", "linha 1", "não foi fechado"},
		{"print \"abc", "linha 1", "fechar as aspas"},
		{"l = [1]\nprint l[5]", "linha 2", "posição 5"},
		{"def f a b { return a }\nprint f(1)", "linha 2", "faltou o valor de \"b\""},
		{"def f { return f() }\nf()", "linha 1", "vezes demais"},
		{"x = int \"abc\"", "linha 1", "não é um número inteiro"},
		{"import nada", "linha 1", "não achei o módulo"},
		{"import ruim", "ruim.aiba, linha 2", "divisão por zero"},
		{"x = \"3\"\nif x > 2 { print 1 }", "linha 2", "int("},
		{"generate_image \"gato\"", "linha 1", "ainda não existe"},
		{"x = input()", "linha 1", "entrada acabou"},
		{"return 3", "linha 1", "dentro de uma função"},
		{"a b c", "linha 1", ""},
		{"d = {}\nprint d[\"x\"]", "linha 2", "não existe"},
		{"else { }", "linha 1", "solto"},
	} {
		_, err := roda(t, c[0])
		if err == nil || !strings.Contains(err.Error(), c[1]) || !strings.Contains(err.Error(), c[2]) {
			t.Errorf("%q deu %v", c[0], err)
		}
	}
}

func TestEntrada(t *testing.T) {
	s, err := roda(t, "n = input \"Nome? \"\ni = int(input(\"Idade? \"))\nprint n i + 1", "Ana", "30")
	if err != nil || s != "Nome? Idade? Ana 31\n" {
		t.Fatal(s, err)
	}
}

func TestIA(t *testing.T) {
	for _, c := range [][2]string{
		// aprende uma conta
		{"ai Preco {\n learn [50, 80, 100, 120] [150, 240, 300, 360]\n}\nprint Preco 200\nprint Preco.type", "600.0\nnumber\n"},
		// aprende o OU exclusivo, que uma conta simples não resolve
		{"x = [[0,0],[0,1],[1,0],[1,1]]\nai Xor {\n learn x [\"não\",\"sim\",\"sim\",\"não\"]\n}\nprint Xor x\nprint Xor 1 0\nprint Xor.score", "['não', 'sim', 'sim', 'não']\nsim\n1.0\n"},
		// textos
		{"ai Bot {\n learn [\"quanto custa\", \"qual o preço\", \"onde fica\", \"qual o endereço\"] [\"preco\", \"preco\", \"lugar\", \"lugar\"]\n}\nprint Bot \"me diz o preço\"\nprint Bot.predict \"onde fica a loja?\"\nBot.save \"bot.json\"\nb = load_model \"bot.json\"\nprint b \"quanto custa isso\"", "preco\nlugar\npreco\n"},
		{"m = ai_train [[1],[2],[8],[9]] [True, True, False, False]\nprint ai_predict m [1.5]\nprint ai_predict m [[1],[9]]", "True\n[True, False]\n"},
		{"r = nlp_sentiment \"Não gostei, atendimento péssimo\"\nprint r[\"sentimento\"]\nprint nlp_sentiment(\"Adorei, muito bom!\")[\"sentimento\"]\nprint nlp_sentiment(\"o carro é azul\")[\"sentimento\"]", "negativo\npositivo\nneutro\n"},
		{"print nlp_tokenize \"Oi, mundo!\"\nprint ai_group [[1,1],[1,2],[9,9],[9,8]] 2", "['Oi', ',', 'mundo', '!']\n[0, 0, 1, 1]\n"},
		{"print ai_search \"troca de produto\" [\"Entrega em 5 dias\", \"A troca pode ser feita em 7 dias\", \"Aceitamos Pix\"]", "A troca pode ser feita em 7 dias\n"},
	} {
		s, err := roda(t, c[0])
		if err != nil || s != c[1] {
			t.Errorf("programa:\n%s\nsaiu %q\nera  %q\nerro %v", c[0], s, c[1], err)
		}
	}
}

func TestIATeste(t *testing.T) {
	// três flores inventadas, separadas por medidas; mede em exemplos que a IA nunca viu
	s, err := roda(t, "import random\nrandom.seed 3\nx = []\ny = []\nfor i in range 150 {\n k = i % 3\n x.append [k * 2 + random.uniform(-0.8, 0.8), 5 - k + random.uniform(-0.8, 0.8)]\n y.append [\"a\", \"b\", \"c\"][k]\n}\nai Flor {\n learn x y\n test 0.2\n}\nassert Flor.test_score > 0.9, Flor\nassert len(Flor.loss) > 10\nassert Flor.loss[-1] < Flor.loss[0]\nprint \"ok\"\n# senoide: rede neural de verdade\nimport math\na = [i / 10 for i in range 63]\nb = [math.sin(v) for v in a]\nai Onda { learn a b\n epochs 2000 }\nassert abs(Onda(1.57) - 1) < 0.1, Onda(1.57)\nprint \"ok\"")
	if err != nil || s != "ok\nok\n" {
		t.Fatal(s, err)
	}
}

func TestParar(t *testing.T) {
	m := Novo(Ambiente{})
	m.Parar()
	if e := m.Rodar("while True { }", ""); e != ErroParado {
		t.Fatal(e)
	}
}

func TestPassos(t *testing.T) {
	var ps []Passo
	m := Novo(Ambiente{Passo: func(p Passo) { ps = append(ps, p) }, Escreve: func(string) {}})
	if e := m.Rodar("a = 1\nb = a + 1\nprint b", ""); e != nil || len(ps) != 3 || ps[2].Linha != 3 || ps[2].Vars[1] != [2]string{"b", "2"} {
		t.Fatal(ps, e)
	}
}

func FuzzAnalisar(f *testing.F) {
	f.Add("def f a { return a }\nprint f [1]")
	f.Add("ai X { learn [1] [2] }")
	f.Add("x = f\"{a:>3}\" if 1 else {1: 2}")
	f.Fuzz(func(t *testing.T, s string) { analisar(s) })
}

func TestExemplos(t *testing.T) {
	as, _ := filepath.Glob("../exemplos/*.aiba")
	for _, a := range as {
		b, _ := os.ReadFile(a)
		if e := Conferir(string(b)); e != nil {
			t.Error(a, e)
		}
	}
}

func TestFormatar(t *testing.T) {
	s, e := Formatar("def f a {\n  x = [\n1,\n2\n]   \nif a {\nreturn x\n} else {\nreturn 0\n}\n}\n\n\n\nt = \"\"\"a\n  b\"\"\"\nprint f 1")
	q := "def f a {\n    x = [\n        1,\n        2\n    ]\n    if a {\n        return x\n    } else {\n        return 0\n    }\n}\n\nt = \"\"\"a\n  b\"\"\"\nprint f 1\n"
	if e != nil || s != q {
		t.Fatalf("%q %v", s, e)
	}
}
