package local

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/vitorneto43/aiba-lang/motor"
	"github.com/vitorneto43/aiba-lang/pacote"
	"github.com/vitorneto43/aiba-lang/sessao"
)

// Servidor é a parte da IDE que roda no computador. Só atende este computador, e só quem tem a chave.
type Servidor struct {
	Chave string
	Pasta string
	raiz  *os.Root
	s     *sessao.Sessao
	mu    sync.Mutex
	telas map[chan []byte]bool
	pm    sync.RWMutex // troca de pasta
	termo *terminal
	aqui  string // pasta em que o terminal está
	vazio time.Time
	porta string
}

func existe(p string) bool { _, err := os.Stat(p); return err == nil }

// Pasta dos programas: Documentos/Aiba. No Mac, a pasta Aiba do usuário.
func PastaPadrao() (string, error) {
	if p := os.Getenv("AIBA_PASTA"); p != "" {
		return p, os.MkdirAll(p, 0o755)
	}
	c, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if runtime.GOOS == "darwin" {
		// Fora de Documentos o Mac não pede permissão. Quem já tem programas lá continua com eles.
		if p := filepath.Join(c, "Documents", "Aiba"); existe(p) {
			if _, err := os.ReadDir(p); err == nil {
				return p, nil
			}
		}
		p := filepath.Join(c, "Aiba")
		return p, os.MkdirAll(p, 0o755)
	}
	base := c
	for _, d := range []string{"OneDrive/Documentos", "OneDrive/Documents", "Documents", "Documentos"} {
		if i, e := os.Stat(filepath.Join(c, d)); e == nil && i.IsDir() {
			base = filepath.Join(c, d)
			break
		}
	}
	p := filepath.Join(base, "Aiba")
	return p, os.MkdirAll(p, 0o755)
}

func NovoServidor(pasta string) (*Servidor, error) {
	r, err := os.OpenRoot(pasta)
	if err != nil {
		return nil, err
	}
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	v := &Servidor{Chave: hex.EncodeToString(b), Pasta: pasta, raiz: r, telas: map[chan []byte]bool{}, vazio: time.Now().Add(10 * time.Minute)}
	v.aqui = pasta
	v.s = &sessao.Sessao{Emite: v.emite, Base: motor.Ambiente{
		Abre: func(n string) ([]byte, error) {
			f, err := v.r().Open(filepath.Clean(n))
			if err != nil {
				if !errors.Is(err, fs.ErrNotExist) {
					err = errors.New("na IDE, o programa só abre arquivos da pasta Aiba")
				}
				return nil, err
			}
			defer f.Close()
			return io.ReadAll(f)
		},
		Grava:  func(n string, b []byte) error { return v.grava(filepath.Clean(n), b) },
		Pacote: pacote.Achar,
		Python: AbrirPython(func() string { v.pm.RLock(); defer v.pm.RUnlock(); return v.Pasta }),
		Pede:   Pede,
		Var:    os.Getenv,
	}}
	return v, nil
}

func (v *Servidor) r() *os.Root { v.pm.RLock(); defer v.pm.RUnlock(); return v.raiz }

// Trocar abre outra pasta de projeto.
func (v *Servidor) Trocar(p string) error {
	p, err := filepath.Abs(p)
	if err != nil {
		return err
	}
	if i, err := os.Stat(p); err != nil || !i.IsDir() {
		return errors.New("esta pasta não existe")
	}
	r, err := os.OpenRoot(p)
	if err != nil {
		return errors.New("o computador não deixou abrir esta pasta")
	}
	v.pm.Lock()
	v.raiz, v.Pasta, v.aqui = r, p, p
	v.pm.Unlock()
	return nil
}

func (v *Servidor) grava(n string, b []byte) error {
	if d := filepath.Dir(n); d != "." {
		if err := v.r().MkdirAll(d, 0o755); err != nil {
			return errors.New("não consegui criar a pasta")
		}
	}
	f, err := v.r().Create(n)
	if err != nil {
		if !errors.Is(err, fs.ErrPermission) {
			err = errors.New("na IDE, o programa só grava dentro da pasta Aiba")
		}
		return err
	}
	_, err = f.Write(b)
	if e := f.Close(); err == nil {
		err = e
	}
	return err
}

func (v *Servidor) emite(e sessao.Evento) {
	b, _ := json.Marshal(e)
	v.mu.Lock()
	cs := make([]chan []byte, 0, len(v.telas))
	for c := range v.telas {
		cs = append(cs, c)
	}
	v.mu.Unlock()
	for _, c := range cs {
		select {
		case c <- b:
		case <-time.After(2 * time.Second):
		}
	}
}

var parteOk = regexp.MustCompile(`^[\p{L}\p{N}_][\p{L}\p{N} ._()+@-]{0,99}$`)

// nomeOk aceita caminhos dentro do projeto. Dos escondidos, só a pasta .aiba e o .gitignore.
func nomeOk(n string) bool {
	if len(n) > 300 {
		return false
	}
	ps := strings.Split(n, "/")
	for i, p := range ps {
		if i == 0 && len(ps) > 1 && (p == ".aiba" || p == ".github") || i == len(ps)-1 && p == ".gitignore" {
			continue
		}
		if !parteOk.MatchString(p) || strings.HasSuffix(p, ".") || strings.HasSuffix(p, " ") {
			return false
		}
	}
	return true
}

func (v *Servidor) lista() []string {
	r := []string{}
	fs.WalkDir(v.r().FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if n := d.Name(); p != "." && (n == ".git" || n == "node_modules" || n == "__pycache__" || n == ".venv" || strings.Count(p, "/") > 8) {
				return fs.SkipDir
			}
			return nil
		}
		if d.Type().IsRegular() && nomeOk(p) {
			r = append(r, p)
		}
		if len(r) >= 5000 {
			return fs.SkipAll
		}
		return nil
	})
	return r
}

func (v *Servidor) Abrir(telas fs.FS) (string, http.Handler, net.Listener, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, nil, err
	}
	v.porta = l.Addr().String()
	return "http://" + v.porta + "/?k=" + v.Chave, v.rotas(telas), l, nil
}

func (v *Servidor) rotas(telas fs.FS) http.Handler {
	m := http.NewServeMux()
	m.Handle("GET /", http.FileServerFS(telas))
	m.HandleFunc("GET /api/eventos", v.eventos)
	m.HandleFunc("GET /api/pasta", func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, v.Pasta) })
	m.HandleFunc("GET /api/arquivos", func(w http.ResponseWriter, _ *http.Request) { json.NewEncoder(w).Encode(v.lista()) })
	m.HandleFunc("GET /api/config", func(w http.ResponseWriter, _ *http.Request) {
		b, err := os.ReadFile(arqConfig())
		if err != nil {
			b = []byte("{}")
		}
		w.Write(b)
	})
	m.HandleFunc("PUT /api/config", func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 30<<20))
		if err != nil || !json.Valid(b) || os.MkdirAll(pacote.Casa(), 0o755) != nil || os.WriteFile(arqConfig()+".novo", b, 0o600) != nil || os.Rename(arqConfig()+".novo", arqConfig()) != nil {
			http.Error(w, "Não consegui guardar os ajustes.", 500)
		}
	})
	nome := func(w http.ResponseWriter, r *http.Request) string {
		n := r.URL.Query().Get("n")
		if !nomeOk(n) {
			http.Error(w, "Este nome não serve.", 400)
			return ""
		}
		return n
	}
	m.HandleFunc("GET /api/arquivo", func(w http.ResponseWriter, r *http.Request) {
		if n := nome(w, r); n != "" {
			f, err := v.r().Open(n)
			if err != nil {
				http.Error(w, "Não achei o arquivo.", 404)
				return
			}
			defer f.Close()
			w.Header().Set("Content-Type", "application/octet-stream")
			io.Copy(w, f)
		}
	})
	m.HandleFunc("PUT /api/arquivo", func(w http.ResponseWriter, r *http.Request) {
		if n := nome(w, r); n != "" {
			b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 25<<20))
			if err == nil {
				err = v.grava(n, b)
			}
			if err != nil {
				http.Error(w, "O computador não deixou gravar na pasta.", 500)
			}
		}
	})
	m.HandleFunc("DELETE /api/arquivo", func(w http.ResponseWriter, r *http.Request) {
		if n := nome(w, r); n != "" {
			if err := v.r().Remove(n); err != nil {
				http.Error(w, "Não consegui apagar.", 500)
				return
			}
			// some também com as pastas que ficaram vazias
			for d := filepath.Dir(n); d != "." && v.r().Remove(d) == nil; d = filepath.Dir(d) {
			}
		}
	})
	m.HandleFunc("POST /api/{f}", func(w http.ResponseWriter, r *http.Request) {
		var p struct {
			Codigo, Nome, S, De, Para string
			Depurar                   bool
			Paradas                   []int
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 10<<20)).Decode(&p) != nil {
			http.Error(w, "Pedido inválido.", 400)
			return
		}
		switch r.PathValue("f") {
		case "rodar":
			v.s.Rodar(p.Codigo, p.Nome, p.Depurar, p.Paradas)
		case "parar":
			v.s.Parar()
		case "entrada":
			v.s.Entrada(p.S)
		case "passo":
			v.s.Passo(p.S)
		case "conferir":
			json.NewEncoder(w).Encode(sessao.Conferir(p.Codigo))
			return
		case "conversa":
			v.s.Conversa(p.S)
		case "formatar":
			t, err := motor.Formatar(p.Codigo)
			if err != nil {
				io.WriteString(w, "null")
				return
			}
			json.NewEncoder(w).Encode(t)
			return
		case "renomear":
			if !nomeOk(p.De) || !nomeOk(p.Para) {
				http.Error(w, "Este nome não serve.", 400)
				return
			}
			if d := filepath.Dir(p.Para); d != "." {
				v.r().MkdirAll(d, 0o755)
			}
			if err := v.r().Rename(p.De, p.Para); err != nil {
				http.Error(w, "Não consegui mudar o nome.", 500)
				return
			}
			for d := filepath.Dir(p.De); d != "." && v.r().Remove(d) == nil; d = filepath.Dir(d) {
			}
		case "abrirpasta":
			d := p.S
			if d == "" {
				d = escolhePasta()
			}
			if d == "" {
				io.WriteString(w, `{"nada":true}`)
				return
			}
			if err := v.Trocar(d); err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
		case "termo":
			v.mandaTermo(p.S)
		case "termoparar":
			v.paraTermo()
		default:
			http.NotFound(w, r)
			return
		}
		io.WriteString(w, "{}")
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// outro site aberto no navegador não pode mandar comandos para cá
		if r.Host != v.porta || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://"+v.porta) {
			http.Error(w, "Não permitido.", 403)
			return
		}
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "SAMEORIGIN")
		if r.URL.Path == "/plugin.html" || r.URL.Path == "/plugin.js" {
			h.Set("Access-Control-Allow-Origin", "*") // o plugin roda isolado, sem origem
		} else {
			h.Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; img-src 'self' blob: data:; connect-src 'self' https://api.github.com https://raw.githubusercontent.com https://cdn.jsdelivr.net; frame-src 'self'; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'self'")
		}
		h.Set("Referrer-Policy", "no-referrer")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			k := r.Header.Get("X-Aiba")
			if r.URL.Path == "/api/eventos" {
				k = r.URL.Query().Get("k")
			}
			if subtle.ConstantTimeCompare([]byte(k), []byte(v.Chave)) != 1 {
				http.Error(w, "Não permitido.", 403)
				return
			}
		}
		m.ServeHTTP(w, r)
	})
}

func (v *Servidor) eventos(w http.ResponseWriter, r *http.Request) {
	f, ok := w.(http.Flusher)
	if !ok {
		return
	}
	c := make(chan []byte, 64)
	v.mu.Lock()
	v.telas[c] = true
	v.mu.Unlock()
	defer func() {
		v.mu.Lock()
		delete(v.telas, c)
		v.vazio = time.Now().Add(15 * time.Second)
		v.mu.Unlock()
	}()
	w.Header().Set("Content-Type", "text/event-stream")
	fmt.Fprint(w, ": oi\n\n")
	f.Flush()
	t := time.NewTicker(20 * time.Second)
	defer t.Stop()
	for {
		select {
		case b := <-c:
			fmt.Fprintf(w, "data: %s\n\n", b)
		case <-t.C:
			fmt.Fprint(w, ": aqui\n\n")
		case <-r.Context().Done():
			return
		}
		f.Flush()
	}
}

// EsperaFechar volta quando a pessoa fecha a janela da IDE.
func (v *Servidor) EsperaFechar() {
	for {
		time.Sleep(time.Second)
		v.mu.Lock()
		acabou := len(v.telas) == 0 && time.Now().After(v.vazio)
		v.mu.Unlock()
		if acabou {
			v.s.Parar()
			v.paraTermo()
			return
		}
	}
}
