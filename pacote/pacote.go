// Package pacote cuida dos pacotes, dos ambientes e das versões da Aiba.
package pacote

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/vitorneto43/aiba-lang/motor"
)

// Ficha é o aiba.json de um pacote ou de um projeto.
type Ficha struct {
	Nome      string   `json:"nome"`
	Versao    string   `json:"versao"`
	Descricao string   `json:"descricao"`
	Autor     string   `json:"autor,omitempty"`
	Aiba      string   `json:"aiba,omitempty"` // versão mínima da linguagem
	Arquivos  []string `json:"arquivos,omitempty"`
	Usa       []string `json:"usa"`
	Python    []string `json:"python,omitempty"` // bibliotecas do Python que ele usa
	Origem    string   `json:"origem,omitempty"`
}

// Indice é a lista de pacotes e plugins conhecidos.
type Indice struct {
	Pacotes []Ficha `json:"pacotes"`
	Plugins []Ficha `json:"plugins"`
}

const (
	repo      = "vitorneto43/aiba-lang"
	maxArq    = 5 << 20
	maxPacote = 60
)

func loja() string {
	if l := os.Getenv("AIBA_LOJA"); l != "" {
		return strings.TrimSuffix(l, "/")
	}
	return "https://raw.githubusercontent.com"
}
func lancamentos() string {
	if l := os.Getenv("AIBA_LANCAMENTOS"); l != "" {
		return strings.TrimSuffix(l, "/")
	}
	return "https://github.com/" + repo + "/releases"
}

var (
	reNome   = regexp.MustCompile(`^[a-z][a-z0-9_]{1,40}$`)
	reOrigem = regexp.MustCompile(`^([A-Za-z0-9-]+)/([A-Za-z0-9._-]+)((?:/[A-Za-z0-9._-]+)*)(?:@([A-Za-z0-9._-]+))?$`)
	reVersao = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	reAmb    = regexp.MustCompile(`^[\p{L}\p{N}][\p{L}\p{N}_-]{0,40}$`)
)

// reserva é outro endereço para o mesmo arquivo, para quando o GitHub falha.
func reserva(u string) string {
	p, ok := strings.CutPrefix(u, "https://raw.githubusercontent.com/")
	if !ok {
		return ""
	}
	q := strings.SplitN(p, "/", 4)
	if len(q) < 4 {
		return ""
	}
	ref := "@" + q[2]
	if q[2] == "HEAD" {
		ref = ""
	}
	return "https://cdn.jsdelivr.net/gh/" + q[0] + "/" + q[1] + ref + "/" + q[3]
}

func baixa(u string, limite int64) ([]byte, error) {
	b, err := baixa1(u, limite)
	if r := reserva(u); r != "" && err != nil && !errors.Is(err, fs.ErrNotExist) {
		if q, e := baixa1(r, limite); e == nil || errors.Is(e, fs.ErrNotExist) {
			return q, e
		}
	}
	return b, err
}

func baixa1(u string, limite int64) ([]byte, error) {
	c := http.Client{Timeout: 5 * time.Minute}
	r, err := c.Get(u)
	for i := 1; i < 3 && (err != nil || r.StatusCode >= 500); i++ { // a internet às vezes falha por um instante
		if err == nil {
			r.Body.Close()
		}
		time.Sleep(time.Duration(i) * time.Second)
		r, err = c.Get(u)
	}
	if err != nil {
		return nil, errors.New("não consegui baixar. Confira a internet")
	}
	defer r.Body.Close()
	if r.StatusCode == 404 {
		return nil, fs.ErrNotExist
	}
	if r.StatusCode != 200 {
		return nil, fmt.Errorf("o servidor respondeu com o código %d", r.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, limite+1))
	if err == nil && int64(len(b)) > limite {
		err = errors.New("o arquivo é grande demais")
	}
	return b, err
}

// Catalogo baixa a lista oficial.
func Catalogo() (*Indice, error) {
	b, err := baixa(loja()+"/"+repo+"/HEAD/loja/indice.json", maxArq)
	if err != nil {
		return nil, err
	}
	i := &Indice{}
	return i, json.Unmarshal(b, i)
}

func seguro(a string) bool {
	if a == "" || strings.Contains(a, "\\") || path.IsAbs(a) || path.Clean(a) != a || strings.HasPrefix(a, "..") || strings.HasPrefix(a, ".") || strings.Contains(a, ":") {
		return false
	}
	switch path.Ext(a) {
	case ".aiba", ".json", ".csv", ".txt", ".md":
		return true
	}
	return false
}

// MaisNova diz se a versão a é maior que a b.
func MaisNova(a, b string) bool {
	p, q := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < 3; i++ {
		var x, y int
		if i < len(p) {
			x, _ = strconv.Atoi(p[i])
		}
		if i < len(q) {
			y, _ = strconv.Atoi(q[i])
		}
		if x != y {
			return x > y
		}
	}
	return false
}

// Instalar põe o pacote (e os que ele usa) dentro da pasta. origem: nome do catálogo ou usuario/repositorio.
func Instalar(origem, pasta string, diz func(string)) (*Ficha, error) {
	return instalar(origem, pasta, diz, map[string]bool{})
}
func instalar(origem, pasta string, diz func(string), feitos map[string]bool) (*Ficha, error) {
	end := origem
	if reNome.MatchString(origem) {
		c, err := Catalogo()
		if err != nil {
			return nil, err
		}
		end = ""
		for _, f := range c.Pacotes {
			if f.Nome == origem {
				end = f.Origem
			}
		}
		if end == "" {
			return nil, fmt.Errorf("não existe o pacote %q no catálogo. Para instalar do GitHub, use usuario/repositorio", origem)
		}
	}
	if feitos[end] {
		return nil, nil
	}
	feitos[end] = true
	m := reOrigem.FindStringSubmatch(end)
	if m == nil || strings.Contains(end, "..") {
		return nil, fmt.Errorf("não entendi %q. Use o nome do pacote ou usuario/repositorio", origem)
	}
	ref := m[4]
	if ref == "" {
		ref = "HEAD"
	}
	base := loja() + "/" + m[1] + "/" + m[2] + "/" + ref + m[3] + "/"
	b, err := baixa(base+"aiba.json", maxArq)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%s não tem o arquivo aiba.json, então não é um pacote da Aiba", end)
	}
	if err != nil {
		return nil, err
	}
	f := &Ficha{}
	if json.Unmarshal(b, f) != nil || !reNome.MatchString(f.Nome) {
		return nil, errors.New("o aiba.json deste pacote está com erro")
	}
	if f.Aiba != "" && MaisNova(f.Aiba, motor.Versao) {
		return nil, fmt.Errorf("o pacote %s precisa da Aiba %s ou mais nova. A sua é a %s", f.Nome, f.Aiba, motor.Versao)
	}
	if len(f.Arquivos) == 0 {
		f.Arquivos = []string{f.Nome + ".aiba"}
	}
	if len(f.Arquivos) > maxPacote {
		return nil, errors.New("o pacote tem arquivos demais")
	}
	f.Origem = end
	arqs := map[string][]byte{}
	for _, a := range f.Arquivos {
		if !seguro(a) {
			return nil, fmt.Errorf("o pacote tem um arquivo que não é permitido: %q", a)
		}
		if arqs[a], err = baixa(base+a, maxArq); err != nil {
			return nil, fmt.Errorf("faltou o arquivo %s do pacote: %w", a, err)
		}
		if path.Ext(a) == ".aiba" {
			if e := motor.Conferir(string(arqs[a])); e != nil {
				return nil, fmt.Errorf("o pacote tem erro em %s: %w", a, e)
			}
		}
	}
	for _, u := range f.Usa {
		if _, err := instalar(u, pasta, diz, feitos); err != nil {
			return nil, err
		}
	}
	// primeiro numa pasta nova, para nunca ficar pela metade
	tmp, err := os.MkdirTemp(garante(pasta), ".novo-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	arqs["aiba.json"], _ = json.MarshalIndent(f, "", "  ")
	for a, b := range arqs {
		p := filepath.Join(tmp, filepath.FromSlash(a))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(p, b, 0o644); err != nil {
			return nil, err
		}
	}
	os.Chmod(tmp, 0o755)
	d := filepath.Join(pasta, f.Nome)
	if err := os.RemoveAll(d); err != nil {
		return nil, err
	}
	if err := os.Rename(tmp, d); err != nil {
		return nil, err
	}
	diz(fmt.Sprintf("Instalado: %s %s", f.Nome, f.Versao))
	return f, nil
}
func garante(p string) string { os.MkdirAll(p, 0o755); return p }

func Remover(nome, pasta string) error {
	if !reNome.MatchString(nome) {
		return errors.New("nome de pacote inválido")
	}
	d := filepath.Join(pasta, nome)
	if _, err := os.Stat(d); err != nil {
		return fmt.Errorf("o pacote %s não está instalado", nome)
	}
	return os.RemoveAll(d)
}
func Listar(pasta string) []Ficha {
	r := []Ficha{}
	es, _ := os.ReadDir(pasta)
	for _, e := range es {
		if f, err := LerFicha(filepath.Join(pasta, e.Name(), "aiba.json")); err == nil && f.Nome == e.Name() {
			r = append(r, *f)
		}
	}
	return r
}
func LerFicha(p string) (*Ficha, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	f := &Ficha{}
	return f, json.Unmarshal(b, f)
}

// Criar monta a pasta de um pacote novo.
func Criar(nome string) error {
	if !reNome.MatchString(nome) {
		return errors.New("use só letras minúsculas sem acento, números e _")
	}
	if _, err := os.Stat(nome); err == nil {
		return fmt.Errorf("já existe uma pasta chamada %s", nome)
	}
	if err := os.Mkdir(nome, 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(Ficha{Nome: nome, Versao: "0.1.0", Descricao: "Diga aqui o que o pacote faz", Aiba: motor.Versao, Arquivos: []string{nome + ".aiba"}, Usa: []string{}}, "", "  ")
	for a, t := range map[string]string{"aiba.json": string(b) + "\n", nome + ".aiba": "# " + nome + "\ndef ola quem {\n    return \"Olá, \" + quem\n}\n", "teste.aiba": "import " + nome + "\nassert " + nome + ".ola(\"Ana\") == \"Olá, Ana\"\nprint \"Tudo certo\"\n", "README.md": "# " + nome + "\n\nPara instalar: `aiba pacote instalar SEU-USUARIO/" + nome + "`\n"} {
		if err := os.WriteFile(filepath.Join(nome, a), []byte(t), 0o644); err != nil {
			return err
		}
	}
	return nil
}

/* ---------- ambientes ---------- */

// Casa é a pasta da Aiba no computador da pessoa.
func Casa() string {
	if c := os.Getenv("AIBA_CASA"); c != "" {
		return c
	}
	h, err := os.UserHomeDir()
	if err != nil {
		h = "."
	}
	return filepath.Join(h, ".aiba")
}

type Ambiente struct {
	Nome string `json:"nome"`
	Aiba string `json:"aiba,omitempty"` // versão fixa da linguagem
	// usado ao exportar
	Pacotes []string `json:"pacotes,omitempty"`
	Python  []string `json:"python,omitempty"`
}

func Ativo() string {
	if a := os.Getenv("AIBA_AMBIENTE"); reAmb.MatchString(a) {
		return a
	}
	b, _ := os.ReadFile(filepath.Join(Casa(), "ambiente.txt"))
	if a := strings.TrimSpace(string(b)); reAmb.MatchString(a) {
		if _, err := os.Stat(pastaAmb(a)); err == nil {
			return a
		}
	}
	return "base"
}
func pastaAmb(n string) string { return filepath.Join(Casa(), "ambientes", n) }

// PastaPacotes é onde ficam os pacotes do ambiente em uso.
func PastaPacotes() string { return filepath.Join(pastaAmb(Ativo()), "pacotes") }

func LerAmbiente(n string) Ambiente {
	a := Ambiente{}
	b, _ := os.ReadFile(filepath.Join(pastaAmb(n), "ambiente.json"))
	json.Unmarshal(b, &a)
	a.Nome = n
	return a
}
func Ambientes() []string {
	r := []string{"base"}
	es, _ := os.ReadDir(filepath.Join(Casa(), "ambientes"))
	for _, e := range es {
		if e.IsDir() && e.Name() != "base" {
			r = append(r, e.Name())
		}
	}
	sort.Strings(r[1:])
	return r
}
func CriarAmbiente(a Ambiente, diz func(string)) error {
	if !reAmb.MatchString(a.Nome) {
		return errors.New("o nome do ambiente só pode ter letras, números, _ e -")
	}
	d := pastaAmb(a.Nome)
	if _, err := os.Stat(d); err == nil {
		return fmt.Errorf("já existe o ambiente %s", a.Nome)
	}
	if a.Aiba != "" && a.Aiba != motor.Versao {
		if err := InstalarVersao(a.Aiba, diz); err != nil {
			return err
		}
	}
	ps := a.Pacotes
	a.Pacotes, a.Python = nil, nil
	if err := os.MkdirAll(filepath.Join(d, "pacotes"), 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(a, "", "  ")
	if err := os.WriteFile(filepath.Join(d, "ambiente.json"), b, 0o644); err != nil {
		return err
	}
	for _, p := range ps {
		if _, err := Instalar(p, filepath.Join(d, "pacotes"), diz); err != nil {
			return err
		}
	}
	return nil
}
func UsarAmbiente(n string) error {
	if _, err := os.Stat(pastaAmb(n)); n != "base" && (err != nil || !reAmb.MatchString(n)) {
		return fmt.Errorf("não existe o ambiente %s. Crie com: aiba ambiente criar %s", n, n)
	}
	garante(Casa())
	return os.WriteFile(filepath.Join(Casa(), "ambiente.txt"), []byte(n), 0o644)
}
func ApagarAmbiente(n string) error {
	if n == "base" || !reAmb.MatchString(n) {
		return errors.New("este ambiente não pode ser apagado")
	}
	if _, err := os.Stat(pastaAmb(n)); err != nil {
		return fmt.Errorf("não existe o ambiente %s", n)
	}
	if Ativo() == n {
		UsarAmbiente("base")
	}
	return os.RemoveAll(pastaAmb(n))
}
func Exportar(python []string) ([]byte, error) {
	a := LerAmbiente(Ativo())
	a.Python = python
	if a.Aiba == "" {
		a.Aiba = motor.Versao
	}
	for _, f := range Listar(PastaPacotes()) {
		a.Pacotes = append(a.Pacotes, f.Origem)
	}
	return json.MarshalIndent(a, "", "  ")
}

// Achar abre um pacote instalado no ambiente em uso.
func Achar(n string) (string, []byte, error) {
	nome, resto, _ := strings.Cut(n, "/")
	if resto == "" {
		resto = nome
	}
	if !reNome.MatchString(nome) || !seguro(resto+".aiba") {
		return "", nil, fs.ErrNotExist
	}
	p := filepath.Join(PastaPacotes(), nome, filepath.FromSlash(resto)+".aiba")
	b, err := os.ReadFile(p)
	return filepath.ToSlash(p), b, err
}

/* ---------- versões ---------- */

type Lancamento struct {
	Versao   string            `json:"versao"`
	Novidade string            `json:"novidade"`
	Arquivos map[string]string `json:"arquivos"` // nome do programa e a soma sha256
}

func Ultima() (*Lancamento, error) { return lancamento("latest/download") }
func lancamento(v string) (*Lancamento, error) {
	b, err := baixa(lancamentos()+"/"+v+"/versao.json", maxArq)
	if err != nil {
		return nil, err
	}
	l := &Lancamento{}
	if json.Unmarshal(b, l) != nil || !reVersao.MatchString(l.Versao) {
		return nil, errors.New("não entendi a lista de versões")
	}
	return l, nil
}
func programa() string {
	n := "aiba-" + runtime.GOOS + "-" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		n += ".exe"
	}
	return n
}
func arqVersao(v string) string { return filepath.Join(Casa(), "versoes", v, programa()) }

// InstalarVersao baixa outra versão da linguagem, que fica ao lado da atual.
func InstalarVersao(v string, diz func(string)) error {
	if !reVersao.MatchString(v) {
		return errors.New("escreva a versão com três números, como 2.1.0")
	}
	if _, err := os.Stat(arqVersao(v)); err == nil {
		return nil
	}
	l, err := lancamento("download/v" + v)
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("não existe a versão %s da Aiba", v)
	}
	if err != nil {
		return err
	}
	soma := l.Arquivos[programa()]
	if soma == "" {
		return errors.New("esta versão não tem programa para este computador")
	}
	diz("Baixando a Aiba " + v + "...")
	b, err := baixa(lancamentos()+"/download/v"+v+"/"+programa(), 100<<20)
	if err != nil {
		return err
	}
	if h := sha256.Sum256(b); hex.EncodeToString(h[:]) != soma {
		return errors.New("o arquivo baixado não confere com o original. Nada foi instalado")
	}
	p := arqVersao(v)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(p+".novo", b, 0o755); err != nil {
		return err
	}
	return os.Rename(p+".novo", p)
}
func Versoes() []string {
	r := []string{motor.Versao}
	es, _ := os.ReadDir(filepath.Join(Casa(), "versoes"))
	for _, e := range es {
		if _, err := os.Stat(arqVersao(e.Name())); err == nil && e.Name() != motor.Versao {
			r = append(r, e.Name())
		}
	}
	sort.Slice(r, func(i, j int) bool { return MaisNova(r[i], r[j]) })
	return r
}

// OutraVersao devolve o programa que o ambiente pede, se não for este.
func OutraVersao() string {
	v := LerAmbiente(Ativo()).Aiba
	if v == "" || v == motor.Versao || !reVersao.MatchString(v) {
		return ""
	}
	if p := arqVersao(v); os.Getenv("AIBA_JA_TROCOU") == "" {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}
