package local

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/vitorneto43/aiba-lang/pacote"
	"github.com/vitorneto43/aiba-lang/sessao"
)

func arqConfig() string { return filepath.Join(pacote.Casa(), "ide.json") }

type terminal struct {
	cmd *exec.Cmd
	in  io.WriteCloser
}

func (v *Servidor) fala(s string) { v.emite(sessao.Evento{T: "termo", S: s}) }

// mandaTermo roda um comando, ou manda o texto para o que já está rodando.
func (v *Servidor) mandaTermo(s string) {
	v.mu.Lock()
	t := v.termo
	v.mu.Unlock()
	if t != nil {
		io.WriteString(t.in, s+"\n")
		return
	}
	fim := func(cod int) {
		v.emite(sessao.Evento{T: "termofim", S: v.aqui, Linha: cod})
	}
	s = strings.TrimSpace(s)
	if s == "cd" || strings.HasPrefix(s, "cd ") && !strings.ContainsAny(s, "&|;") {
		d := strings.Trim(strings.TrimSpace(s[2:]), `"'`)
		if d == "" {
			d = v.Pasta
		} else if d == "~" {
			d, _ = os.UserHomeDir()
		} else if !filepath.IsAbs(d) {
			d = filepath.Join(v.aqui, d)
		}
		if i, err := os.Stat(d); err != nil || !i.IsDir() {
			v.fala("Esta pasta não existe.\n")
			fim(1)
			return
		}
		v.aqui = filepath.Clean(d)
		fim(0)
		return
	}
	var c *exec.Cmd
	if runtime.GOOS == "windows" {
		c = exec.Command("cmd")
		linhaWindows(c, `cmd /S /C "chcp 65001 >NUL & cmd /S /C "`+s+`""`)
	} else {
		sh := os.Getenv("SHELL")
		if sh == "" {
			sh = "/bin/sh"
		}
		c = exec.Command(sh, "-c", s)
	}
	c.Dir = v.aqui
	c.Env = os.Environ()
	if e, err := os.Executable(); err == nil { // acha o comando aiba que veio junto
		c.Env = append(c.Env, "PATH="+filepath.Dir(e)+string(os.PathListSeparator)+os.Getenv("PATH"))
	}
	grupo(c)
	in, err := c.StdinPipe()
	r, w, err2 := os.Pipe()
	if err != nil || err2 != nil {
		v.fala("Não consegui abrir o terminal.\n")
		fim(1)
		return
	}
	c.Stdout, c.Stderr = w, w
	if err := c.Start(); err != nil {
		w.Close()
		r.Close()
		v.fala(fmt.Sprintf("Não consegui rodar: %v\n", err))
		fim(1)
		return
	}
	w.Close()
	v.mu.Lock()
	v.termo = &terminal{c, in}
	v.mu.Unlock()
	go func() {
		lido := make(chan struct{})
		go func() {
			defer close(lido)
			b := make([]byte, 16<<10)
			n := 0
			for {
				k, err := r.Read(b[n:])
				n += k
				q := n
				for i := 1; i <= 3 && i <= n && err == nil; i++ { // não corta uma letra no meio
					if c := b[n-i]; utf8.RuneStart(c) {
						if !utf8.FullRune(b[n-i : n]) {
							q = n - i
						}
						break
					}
				}
				if q > 0 {
					v.fala(strings.ToValidUTF8(string(b[:q]), "?"))
					n = copy(b, b[q:n])
				}
				if err != nil {
					return
				}
			}
		}()
		err := c.Wait()
		select { // um programa que ficou ligado não segura o terminal
		case <-lido:
		case <-time.After(500 * time.Millisecond):
		}
		go r.Close()
		v.mu.Lock()
		v.termo = nil
		v.mu.Unlock()
		cod := 0
		if err != nil {
			cod = 1
			if c.ProcessState != nil {
				cod = c.ProcessState.ExitCode()
			}
		}
		fim(cod)
	}()
}

func (v *Servidor) paraTermo() {
	v.mu.Lock()
	t := v.termo
	v.mu.Unlock()
	if t != nil {
		mata(t.cmd)
	}
}

// escolhePasta abre a janela do próprio sistema.
func escolhePasta() string {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		c = exec.Command("powershell", "-NoProfile", "-STA", "-Command", `[Console]::OutputEncoding=[Text.Encoding]::UTF8;Add-Type -AssemblyName System.Windows.Forms;$j=New-Object System.Windows.Forms.Form;$j.TopMost=$true;$d=New-Object System.Windows.Forms.FolderBrowserDialog;$d.Description='Escolha a pasta do projeto';if($d.ShowDialog($j) -eq 'OK'){[Console]::Write($d.SelectedPath)}`)
		escondido(c)
	case "darwin":
		c = exec.Command("osascript", "-e", `POSIX path of (choose folder with prompt "Escolha a pasta do projeto")`)
	default:
		c = exec.Command("zenity", "--file-selection", "--directory", "--title=Escolha a pasta do projeto")
	}
	b, _ := c.Output()
	return strings.TrimSpace(string(b))
}
