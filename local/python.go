package local

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/vitorneto43/aiba-lang/motor"
	"github.com/vitorneto43/aiba-lang/pacote"
)

type ponte struct {
	c    *exec.Cmd
	in   io.WriteCloser
	r    *bufio.Reader
	erro *fimDe
	uma  sync.Once
}

// fimDe guarda só o fim do que o Python escreveu na saída de erros.
type fimDe struct {
	mu sync.Mutex
	b  []byte
}

func (f *fimDe) Write(p []byte) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.b = append(f.b, p...)
	if len(f.b) > 4000 {
		f.b = append([]byte{}, f.b[len(f.b)-4000:]...)
	}
	return len(p), nil
}

func (p *ponte) Manda(b []byte) error {
	_, err := p.in.Write(append(b, '\n'))
	return err
}
func (p *ponte) Recebe() ([]byte, error) { return p.r.ReadBytes('\n') }
func (p *ponte) Mata() {
	p.uma.Do(func() {
		p.in.Close()
		mata(p.c)
		go p.c.Wait()
	})
}

func pastaPy() string {
	return filepath.Join(pacote.Casa(), "ambientes", pacote.Ativo(), "python")
}
func pyDoAmbiente() string {
	if runtime.GOOS == "windows" {
		return filepath.Join(pastaPy(), "Scripts", "python.exe")
	}
	return filepath.Join(pastaPy(), "bin", "python")
}

// ArrumaPath põe no PATH as pastas onde o Python costuma ficar no Mac. Um programa aberto pelo ícone não as recebe.
// No terminal, a escolha da pessoa vem antes.
func ArrumaPath(icone bool) {
	if runtime.GOOS != "darwin" {
		return
	}
	ps := filepath.SplitList(os.Getenv("PATH"))
	c, _ := os.UserHomeDir()
	novas := []string{}
	for _, p := range []string{"/Library/Frameworks/Python.framework/Versions/Current/bin", "/opt/homebrew/bin", "/usr/local/bin", filepath.Join(c, ".pyenv/shims"), filepath.Join(c, "miniconda3/bin"), filepath.Join(c, "anaconda3/bin")} {
		if !slices.Contains(ps, p) && existe(p) {
			novas = append(novas, p)
		}
	}
	if icone {
		novas = append(novas, ps...)
	} else {
		novas = append(ps, novas...)
	}
	os.Setenv("PATH", strings.Join(novas, ":"))
}

// procuraPy acha os programas com o nome pedido, na ordem do PATH.
func procuraPy(n string) (r []string) {
	if runtime.GOOS != "darwin" {
		if q, err := exec.LookPath(n); err == nil {
			r = append(r, q)
		}
		return
	}
	for _, d := range filepath.SplitList(os.Getenv("PATH")) {
		if q, err := exec.LookPath(filepath.Join(d, n)); err == nil && filepath.IsAbs(q) && pyDeVerdade(q) {
			r = append(r, q)
		}
	}
	return
}

// pyDeVerdade evita o python3 de enfeite do Mac: sem as ferramentas da Apple, ele só abre um instalador na tela.
func pyDeVerdade(q string) bool {
	if runtime.GOOS != "darwin" || !strings.HasPrefix(q, "/usr/bin/") {
		return true
	}
	b, err := exec.Command("/usr/bin/xcode-select", "-p").Output()
	return err == nil && existe(filepath.Join(strings.TrimSpace(string(b)), "usr/bin/python3"))
}

var errSemPy = errors.New("não achei o Python neste computador")

// AcharPython procura primeiro o Python do ambiente, depois o do computador.
func AcharPython(soSistema bool) (string, error) {
	if p := pyDoAmbiente(); !soSistema {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	for _, n := range []string{"python3", "python", "py"} {
		for _, q := range procuraPy(n) {
			c := exec.Command(q, "-c", "import sys;print(sys.executable if sys.version_info>=(3,8) else '')")
			escondido(c)
			b, err := c.Output()
			if s := strings.TrimSpace(string(b)); err == nil && s != "" {
				return s, nil
			}
		}
	}
	return "", errSemPy
}

// AbrirPython liga o Python ao programa. A pasta é a do projeto.
func AbrirPython(pasta func() string) func() (motor.Ponte, error) {
	return func() (motor.Ponte, error) {
		q, err := AcharPython(false)
		if err != nil {
			return nil, err
		}
		c := exec.Command(q, "-u", "-c", motor.PonteCodigo)
		c.Dir = pasta()
		c.Env = append(os.Environ(), "PYTHONIOENCODING=utf-8", "PYTHONUTF8=1")
		escondido(c)
		grupo(c)
		p := &ponte{c: c, erro: &fimDe{}}
		c.Stderr = p.erro
		if p.in, err = c.StdinPipe(); err != nil {
			return nil, err
		}
		out, err := c.StdoutPipe()
		if err != nil {
			return nil, err
		}
		p.r = bufio.NewReaderSize(out, 1<<16)
		if err := c.Start(); err != nil {
			return nil, errors.New("não consegui abrir o Python")
		}
		return p, nil
	}
}

var reLib = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*(\[[A-Za-z0-9,._-]+\])?([=<>!~]=?[A-Za-z0-9.*]+(,[=<>!~]=?[A-Za-z0-9.*]+)*)?$`)

// Pip instala, lista ou tira bibliotecas do Python só do ambiente em uso.
func Pip(args []string, out io.Writer) error {
	for i, a := range args {
		if i > 0 && a != "-y" && !reLib.MatchString(a) {
			return errors.New("não entendi o nome " + a)
		}
	}
	if _, err := os.Stat(pyDoAmbiente()); err != nil {
		q, err := AcharPython(true)
		if err != nil {
			return errors.New(errSemPy.Error() + ". Instale em python.org e tente de novo")
		}
		if args[0] != "install" {
			return errors.New("o ambiente " + pacote.Ativo() + " ainda não tem bibliotecas do Python")
		}
		io.WriteString(out, "Preparando o Python do ambiente "+pacote.Ativo()+"...\n")
		if err := os.MkdirAll(filepath.Dir(pastaPy()), 0o755); err != nil {
			return err
		}
		var e bytes.Buffer
		c := exec.Command(q, "-m", "venv", pastaPy())
		c.Stderr, c.Stdout = &e, &e
		escondido(c)
		if err := c.Run(); err != nil {
			os.RemoveAll(pastaPy())
			if runtime.GOOS == "linux" {
				return errors.New("falta uma parte do Python. No Ubuntu, instale com: sudo apt install python3-venv")
			}
			return errors.New("não consegui preparar o Python: " + strings.TrimSpace(e.String()))
		}
	}
	c := exec.Command(pyDoAmbiente(), append([]string{"-m", "pip", "--disable-pip-version-check"}, args...)...)
	c.Stdout, c.Stderr = out, out
	escondido(c)
	return c.Run()
}
