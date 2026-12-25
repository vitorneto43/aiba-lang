// Package sessao liga o motor da Aiba à IDE: a IDE manda comandos e recebe acontecimentos.
package sessao

import (
	"strings"
	"sync"
	"time"

	"github.com/vitorneto43/aiba-lang/motor"
)

// Evento é o que a IDE recebe.
type Evento struct {
	T       string      `json:"t"` // saida, pergunta, grafico, passo, fim, arquivos
	S       string      `json:"s,omitempty"`
	Grafico *motor.Graf `json:"grafico,omitempty"`
	Linha   int         `json:"linha,omitempty"`
	Vars    [][2]string `json:"vars,omitempty"`
	Dica    string      `json:"dica,omitempty"`
	Arquivo string      `json:"arquivo,omitempty"`
	Imagem  []byte      `json:"imagem,omitempty"`
	Parado  bool        `json:"parado,omitempty"`
	Ms      int64       `json:"ms,omitempty"`
}

type Sessao struct {
	Emite   func(Evento)
	Base    motor.Ambiente // Abre, Grava, Pede e Var
	mu      sync.Mutex
	m       *motor.Motor
	fim     chan struct{}
	entrada chan string
	passo   chan string
	paradas map[int]bool
	falas   chan string
	fala    *motor.Motor

	bm  sync.Mutex
	buf strings.Builder
	ult time.Time
}

func (s *Sessao) descarrega() {
	s.bm.Lock()
	t := s.buf.String()
	s.buf.Reset()
	s.ult = time.Now()
	s.bm.Unlock()
	if t != "" {
		s.Emite(Evento{T: "saida", S: t})
	}
}

// Rodar para o programa anterior, se houver, e começa este.
func (s *Sessao) Rodar(codigo, arquivo string, depurar bool, paradas []int) {
	s.Parar()
	s.mu.Lock()
	defer s.mu.Unlock()
	fim := make(chan struct{})
	entrada, passo := make(chan string), make(chan string)
	s.fim, s.entrada, s.passo = fim, entrada, passo
	s.paradas = map[int]bool{}
	for _, l := range paradas {
		s.paradas[l] = true
	}
	a := s.Base
	var m *motor.Motor
	a.Escreve = func(t string) {
		s.bm.Lock()
		s.buf.WriteString(t)
		agora := s.buf.Len() > 16000 || time.Since(s.ult) > 40*time.Millisecond
		cheio := s.buf.Len() > 16000
		s.bm.Unlock()
		if agora {
			s.descarrega()
		}
		if cheio {
			time.Sleep(60 * time.Millisecond) // não afoga a tela
		}
	}
	a.Le = func(p string) (string, bool) {
		s.descarrega()
		s.Emite(Evento{T: "pergunta", S: p})
		select {
		case r := <-entrada:
			return r, true
		case <-fim:
			return "", false
		}
	}
	a.Grafico = func(g motor.Graf) {
		s.descarrega()
		s.Emite(Evento{T: "grafico", Grafico: &g})
	}
	a.Imagem = func(b []byte) {
		s.descarrega()
		s.Emite(Evento{T: "imagem", Imagem: b})
	}
	if g := a.Grava; g != nil {
		a.Grava = func(n string, b []byte) error {
			err := g(n, b)
			if err == nil {
				s.Emite(Evento{T: "arquivos"})
			}
			return err
		}
	}
	if depurar {
		andando := len(paradas) > 0
		pars := s.paradas
		a.Passo = func(p motor.Passo) {
			if andando && !pars[p.Linha] {
				return
			}
			s.descarrega()
			s.Emite(Evento{T: "passo", Linha: p.Linha, Vars: p.Vars})
			select {
			case c := <-passo:
				andando = c == "continuar"
			case <-fim:
			}
		}
	}
	m = motor.Novo(a)
	s.m = m
	go func() {
		// o que ficou guardado aparece mesmo quando o programa espera
		tic := time.NewTicker(80 * time.Millisecond)
		defer tic.Stop()
		for {
			select {
			case <-fim:
				return
			case <-tic.C:
				s.descarrega()
			}
		}
	}()
	go func() {
		ini := time.Now()
		err := m.Rodar(codigo, arquivo)
		m.Fechar()
		s.descarrega()
		e := Evento{T: "fim", Ms: time.Since(ini).Milliseconds()}
		s.mu.Lock()
		if s.m == m {
			s.m = nil
			close(fim)
		}
		s.mu.Unlock()
		if err == motor.ErroParado {
			e.Parado = true
		} else if q, ok := err.(*motor.Erro); ok {
			e.S, e.Dica, e.Linha, e.Arquivo = q.Msg, q.Dica, q.Linha, q.Arquivo
		} else if err != nil {
			e.S = err.Error()
		}
		s.Emite(e)
	}()
}

func (s *Sessao) Parar() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.m != nil {
		s.m.Parar()
		s.m = nil
		close(s.fim)
	}
}
func (s *Sessao) manda(c chan string, t string) {
	if c == nil {
		return
	}
	select {
	case c <- t:
	case <-s.fim:
	case <-time.After(time.Second):
	}
}
func (s *Sessao) Entrada(t string) { s.manda(s.entrada, t) }
func (s *Sessao) Passo(t string)   { s.manda(s.passo, t) }

// Conferir procura erros de escrita sem rodar.
func Conferir(codigo string) *Evento {
	if q, ok := motor.Conferir(codigo).(*motor.Erro); ok {
		return &Evento{T: "conferir", S: q.Msg, Dica: q.Dica, Linha: q.Linha}
	}
	return nil
}

// Conversa roda uma linha de cada vez e lembra dos valores, como no terminal.
func (s *Sessao) Conversa(codigo string) {
	s.mu.Lock()
	if s.falas == nil {
		s.falas = make(chan string, 50)
		a := s.Base
		a.Escreve = func(t string) { s.Emite(Evento{T: "termo", S: t}) }
		a.Le = func(p string) (string, bool) { a.Escreve(p); t, ok := <-s.falas; return t, ok }
		falas := s.falas
		m := motor.Novo(a)
		s.fala = m
		go func() {
			for c := range falas {
				if err := m.RodarSolto(c); err != nil && err != motor.ErroParado {
					a.Escreve(err.Error() + "\n")
				}
				s.Emite(Evento{T: "termofim"})
			}
		}()
	}
	f := s.falas
	s.mu.Unlock()
	f <- codigo
}
