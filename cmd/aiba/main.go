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
)

func main() {
	a := os.Args[1:]
	if len(a) == 0 {
		conversa()
		return
	}
	switch a[0] {
	case "-h", "--help", "ajuda":
		fmt.Println("Como usar:\n  aiba programa.aiba      roda um programa\n  aiba conferir arq.aiba  só confere a escrita\n  aiba                    abre a conversa: digite e veja o resultado\n  aiba versao             mostra a versão")
		return
	case "-v", "--version", "versao", "versão":
		fmt.Println("Aiba " + motor.Versao)
		return
	}
	so := a[0] == "conferir" && len(a) > 1
	arq := a[0]
	if so {
		arq = a[1]
	}
	b, err := os.ReadFile(arq)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Não consegui abrir %q.\n", arq)
		os.Exit(2)
	}
	if so {
		if err := motor.Conferir(string(b)); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("Tudo certo com a escrita.")
		return
	}
	out := bufio.NewWriter(os.Stdout)
	m := motor.Novo(ambiente(out))
	para(m)
	err = m.Rodar(string(b), arq)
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
		Abre:  os.ReadFile,
		Grava: func(n string, b []byte) error { return os.WriteFile(n, b, 0o644) },
		Pede:  local.Pede,
		Var:   os.Getenv,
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
	fmt.Println("Aiba " + motor.Versao + ". Digite o código e aperte Enter. Para sair, digite sair.")
	out := bufio.NewWriter(os.Stdout)
	in := bufio.NewReader(os.Stdin)
	amb := ambiente(out)
	amb.Le = func(p string) (string, bool) {
		fmt.Print(p)
		s, err := in.ReadString('\n')
		return strings.TrimRight(s, "\r\n"), err == nil
	}
	m := motor.Novo(amb)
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
