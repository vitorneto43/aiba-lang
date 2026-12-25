// macaco abre o Macaco, a IDE da linguagem Aiba, em uma janela própria.
package main

import (
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/vitorneto43/aiba-lang/ide"
	"github.com/vitorneto43/aiba-lang/local"
)

func main() {
	local.ArrumaPath(true)
	if err := abre(); err != nil {
		os.WriteFile(filepath.Join(os.TempDir(), "macaco-erro.txt"), []byte(err.Error()), 0o600)
		fmt.Fprintln(os.Stderr, "Não consegui abrir o Macaco:", err)
		os.Exit(1)
	}
}

func abre() error {
	p, err := local.PastaPadrao()
	if err != nil {
		return err
	}
	arq := ""
	if len(os.Args) > 1 { // aberto com dois cliques em um arquivo, ou com uma pasta
		if a, err := filepath.Abs(os.Args[1]); err == nil {
			if i, err := os.Stat(a); err == nil {
				if p = a; !i.IsDir() {
					p, arq = filepath.Dir(a), filepath.Base(a)
				}
			}
		}
	}
	s, err := local.NovoServidor(p)
	if err != nil {
		return err
	}
	telas, err := fs.Sub(ide.Web, "web")
	if err != nil {
		return err
	}
	u, h, l, err := s.Abrir(telas)
	if err != nil {
		return err
	}
	if arq != "" {
		u += "&a=" + url.QueryEscape(arq)
	}
	go (&http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second}).Serve(l)
	if os.Getenv("AIBA_SEM_JANELA") != "" {
		fmt.Println(u)
	} else {
		janela(u)
	}
	s.EsperaFechar()
	return nil
}

// janela procura um navegador que abra sem barra de endereço. Se não achar, usa o navegador padrão.
func janela(u string) {
	app := "--app=" + u
	switch runtime.GOOS {
	case "windows":
		for _, b := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LocalAppData")} {
			for _, n := range []string{`Microsoft\Edge\Application\msedge.exe`, `Google\Chrome\Application\chrome.exe`} {
				if b == "" {
					continue
				}
				q := filepath.Join(b, n)
				if _, err := os.Stat(q); err == nil && exec.Command(q, app, "--window-size=1280,820").Start() == nil {
					return
				}
			}
		}
		exec.Command("rundll32", "url.dll,FileProtocolHandler", u).Start()
	case "darwin":
		for _, n := range []string{"Google Chrome", "Microsoft Edge", "Brave Browser"} {
			if _, err := os.Stat("/Applications/" + n + ".app"); err == nil && exec.Command("open", "-na", n, "--args", app).Start() == nil {
				return
			}
		}
		exec.Command("open", u).Start()
	default:
		for _, n := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "microsoft-edge", "brave-browser"} {
			if q, err := exec.LookPath(n); err == nil && exec.Command(q, app).Start() == nil {
				return
			}
		}
		if exec.Command("xdg-open", u).Start() != nil {
			fmt.Println("Abra este endereço no navegador:", u)
		}
	}
}
