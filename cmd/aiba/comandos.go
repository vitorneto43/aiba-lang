package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/vitorneto43/aiba-lang/local"
	"github.com/vitorneto43/aiba-lang/motor"
	"github.com/vitorneto43/aiba-lang/pacote"
)

const ajuda = `Aiba %s. AI é AIBA.

  aiba programa.aiba               roda um programa
  aiba                             abre a conversa: digite e veja o resultado
  aiba conferir programa.aiba      procura erros de escrita, sem rodar
  aiba formatar programa.aiba      arruma os espaços do código

Pacotes
  aiba pacote procurar             mostra os pacotes do catálogo
  aiba pacote instalar NOME        instala do catálogo
  aiba pacote instalar USUARIO/REPOSITORIO    instala do GitHub
  aiba pacote listar | remover NOME
  aiba pacote criar NOME           começa um pacote seu

Bibliotecas do Python: no programa, use import python.NOME
  aiba python instalar numpy       instala no ambiente em uso
  aiba python listar | remover NOME

Ambientes: cada um com os seus pacotes e a sua versão da Aiba
  aiba ambiente criar NOME [--aiba 2.1.0] [--de ambiente.json]
  aiba ambiente usar NOME | listar | apagar NOME | exportar

Versões
  aiba versao                      mostra a versão em uso
  aiba versao listar | instalar 2.1.0
  aiba atualizar                   diz se saiu uma versão nova`

func diz(s string) { fmt.Println(s) }
func sai(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "Não deu certo:", err)
		os.Exit(1)
	}
}

// comando atende os pedidos que não são rodar um programa. Aceita também os nomes em inglês.
func comando(a []string) bool {
	q := func(i int) string {
		if i < len(a) {
			return a[i]
		}
		return ""
	}
	precisa := func(i int, oque string) string {
		if q(i) == "" {
			sai(fmt.Errorf("faltou dizer %s", oque))
		}
		return q(i)
	}
	switch a[0] {
	case "-h", "--help", "help", "ajuda":
		fmt.Printf(ajuda+"\n", motor.Versao)
	case "-v", "--version", "version", "versao", "versão":
		switch q(1) {
		case "listar", "list":
			for _, v := range pacote.Versoes() {
				if v == motor.Versao {
					v += "  (em uso)"
				}
				diz(v)
			}
		case "instalar", "install":
			sai(pacote.InstalarVersao(precisa(2, "a versão"), diz))
			diz("Pronto. Para usar: aiba ambiente criar NOME --aiba " + a[2])
		default:
			diz("Aiba " + motor.Versao)
		}
	case "atualizar", "update":
		l, err := pacote.Ultima()
		sai(err)
		if pacote.MaisNova(l.Versao, motor.Versao) {
			diz("Saiu a Aiba " + l.Versao + ". " + l.Novidade + "\nBaixe em https://www.veigasoftwares.com.br/aiba/")
		} else {
			diz("Você já tem a versão mais nova: " + motor.Versao)
		}
	case "conferir", "check":
		b, err := os.ReadFile(precisa(1, "o arquivo"))
		sai(err)
		if err := motor.Conferir(string(b)); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		diz("Tudo certo com a escrita.")
	case "formatar", "format":
		p := precisa(1, "o arquivo")
		b, err := os.ReadFile(p)
		sai(err)
		s, err := motor.Formatar(string(b))
		sai(err)
		sai(os.WriteFile(p, []byte(s), 0o644))
		diz("Arrumado: " + p)
	case "install", "instalar":
		comando(append([]string{"pacote", "instalar"}, a[1:]...))
	case "pacote", "pacotes", "package":
		p := pacote.PastaPacotes()
		switch q(1) {
		case "instalar", "install":
			ns := a[2:]
			if len(ns) == 0 {
				f, err := pacote.LerFicha("aiba.json")
				if err != nil {
					sai(fmt.Errorf("diga o nome do pacote"))
				}
				ns = f.Usa
			}
			for _, n := range ns {
				f, err := pacote.Instalar(n, p, diz)
				sai(err)
				if f != nil && len(f.Python) > 0 {
					diz("Este pacote usa o Python: " + strings.Join(f.Python, ", "))
					sai(local.Pip(append([]string{"install"}, f.Python...), os.Stdout))
				}
			}
		case "remover", "remove":
			sai(pacote.Remover(precisa(2, "o pacote"), p))
			diz("Removido: " + a[2])
		case "criar", "create":
			sai(pacote.Criar(precisa(2, "o nome")))
			diz("Criei a pasta " + a[2] + ". Mude o arquivo " + a[2] + ".aiba, teste com teste.aiba e envie a pasta para o GitHub.")
		case "procurar", "search":
			c, err := pacote.Catalogo()
			sai(err)
			for _, f := range c.Pacotes {
				if strings.Contains(f.Nome+" "+f.Descricao, q(2)) {
					fmt.Printf("%-14s %-8s %s\n", f.Nome, f.Versao, f.Descricao)
				}
			}
		case "", "listar", "list":
			fs := pacote.Listar(p)
			if len(fs) == 0 {
				diz("Nenhum pacote no ambiente " + pacote.Ativo() + ". Veja os que existem com: aiba pacote procurar")
			}
			for _, f := range fs {
				fmt.Printf("%-14s %-8s %s\n", f.Nome, f.Versao, f.Descricao)
			}
		default:
			sai(fmt.Errorf("não conheço %q. Veja: aiba ajuda", q(1)))
		}
	case "python":
		switch q(1) {
		case "instalar", "install":
			precisa(2, "a biblioteca")
			sai(local.Pip(append([]string{"install"}, a[2:]...), os.Stdout))
			diz("Pronto. No programa, use: import python." + strings.ReplaceAll(regexp.MustCompile(`^[A-Za-z0-9_.-]+`).FindString(a[2]), "-", "_"))
		case "remover", "remove", "uninstall":
			precisa(2, "a biblioteca")
			sai(local.Pip(append([]string{"uninstall", "-y"}, a[2:]...), os.Stdout))
		case "listar", "list", "":
			sai(local.Pip([]string{"list"}, os.Stdout))
		default:
			sai(fmt.Errorf("não conheço %q. Veja: aiba ajuda", q(1)))
		}
	case "ambiente", "ambientes", "env":
		switch q(1) {
		case "criar", "create":
			e := pacote.Ambiente{}
			n := precisa(2, "o nome")
			for i := 3; i < len(a); i++ {
				switch a[i] {
				case "--aiba":
					i++
					e.Aiba = precisa(i, "a versão")
				case "--de", "--from":
					i++
					b, err := os.ReadFile(precisa(i, "o arquivo"))
					sai(err)
					if json.Unmarshal(b, &e) != nil {
						sai(fmt.Errorf("não entendi o arquivo %s", a[i]))
					}
				default:
					e.Pacotes = append(e.Pacotes, a[i])
				}
			}
			e.Nome = n
			sai(pacote.CriarAmbiente(e, diz))
			sai(pacote.UsarAmbiente(n))
			if len(e.Python) > 0 {
				sai(local.Pip(append([]string{"install"}, e.Python...), os.Stdout))
			}
			diz("Ambiente " + n + " criado e em uso.")
		case "usar", "use", "activate":
			sai(pacote.UsarAmbiente(precisa(2, "o ambiente")))
			diz("Em uso: " + a[2])
		case "apagar", "remove":
			sai(pacote.ApagarAmbiente(precisa(2, "o ambiente")))
			diz("Apagado: " + a[2])
		case "exportar", "export":
			var l bytes.Buffer
			var py []string
			if local.Pip([]string{"freeze"}, &l) == nil {
				py = strings.Fields(l.String())
			}
			b, err := pacote.Exportar(py)
			sai(err)
			diz(string(b))
		case "", "listar", "list":
			for _, n := range pacote.Ambientes() {
				m := "  "
				if n == pacote.Ativo() {
					m = "* "
				}
				v := pacote.LerAmbiente(n).Aiba
				if v != "" {
					v = "  Aiba " + v
				}
				diz(m + n + v)
			}
		default:
			sai(fmt.Errorf("não conheço %q. Veja: aiba ajuda", q(1)))
		}
	default:
		return false
	}
	return true
}

// outraVersao passa a vez para a versão que o ambiente pede.
func outraVersao(a []string) {
	p := pacote.OutraVersao()
	if p == "" || len(a) > 0 && filepath.Ext(a[0]) != ".aiba" {
		return
	}
	c := exec.Command(p, a...)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	c.Env = append(os.Environ(), "AIBA_JA_TROCOU=1")
	if err := c.Run(); err != nil {
		if e, ok := err.(*exec.ExitError); ok {
			os.Exit(e.ExitCode())
		}
		sai(err)
	}
	os.Exit(0)
}
