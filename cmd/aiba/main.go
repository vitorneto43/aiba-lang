// aiba roda programas da linguagem Aiba no terminal.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"

	"github.com/vitorneto43/aiba-lang/local"
	"github.com/vitorneto43/aiba-lang/motor"
	"github.com/vitorneto43/aiba-lang/pacote"
)

func main() {
	local.ArrumaPath(false)
	a := os.Args[1:]
	outraVersao(a)
	if len(a) == 0 {
		conversa()
		return
	}
	if comando(a) {
		return
	}
	arq := a[0]
	b, err := os.ReadFile(arq)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Não consegui abrir %q. Para ver o que dá para fazer: aiba ajuda\n", arq)
		os.Exit(2)
	}
	out := bufio.NewWriter(os.Stdout)
	m := motor.Novo(ambiente(out))
	para(m)
	err = m.Rodar(string(b), arq)
	m.Fechar()
	out.Flush()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func ambiente(out *bufio.Writer) motor.Ambiente {
	in := bufio.NewReader(os.Stdin)
	return motor.Ambiente{
		Escreve: func(s string) {
			out.WriteString(s)
			if strings.Contains(s, "\n") {
				out.Flush()
			}
		},
		Le: func(p string) (string, bool) {
			out.WriteString(p)
			out.Flush()
			s, err := in.ReadString('\n')
			return strings.TrimRight(s, "\r\n"), err == nil || s != ""
		},
		Abre:   os.ReadFile,
		Grava:  func(n string, b []byte) error { return os.WriteFile(n, b, 0o644) },
		Pacote: pacote.Achar,
		Python: local.AbrirPython(func() string { return "" }),
		Imagem: func(b []byte) {
			for i := 1; ; i++ {
				n := fmt.Sprintf("grafico-%d.png", i)
				if _, err := os.Stat(n); err != nil {
					if os.WriteFile(n, b, 0o644) == nil {
						fmt.Fprintf(out, "Gráfico guardado em %s\n", n)
					}
					return
				}
			}
		},
		Pede: local.Pede,
		Var:  os.Getenv,
	}
}
func para(m *motor.Motor) {
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	go func() {
		<-c
		m.Parar()
		<-c
		os.Exit(130)
	}()
}

func conversa() {
	fmt.Println("Aiba " + motor.Versao + ". AI é AIBA. Digite o código e aperte Enter. Para sair, digite sair.")
	out := bufio.NewWriter(os.Stdout)
	in := bufio.NewReader(os.Stdin)
	amb := ambiente(out)
	amb.Le = func(p string) (string, bool) {
		fmt.Print(p)
		s, err := in.ReadString('\n')
		return strings.TrimRight(s, "\r\n"), err == nil
	}
	m := motor.Novo(amb)
	defer m.Fechar()
	cod := ""
	for {
		if cod == "" {
			fmt.Print("aiba> ")
		} else {
			fmt.Print("....> ")
		}
		s, err := in.ReadString('\n')
		if err != nil || (cod == "" && strings.TrimSpace(s) == "sair") {
			fmt.Println()
			return
		}
		cod += s
		if strings.Count(cod, "{") > strings.Count(cod, "}") {
			continue
		}
		e := m.RodarSolto(cod)
		out.Flush()
		if e != nil && !errors.Is(e, motor.ErroParado) {
			fmt.Println(e)
		}
		cod = ""
	}
}
