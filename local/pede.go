// Package local traz o que só existe no computador: internet e arquivos.
package local

import (
	"bytes"
	"io"
	"net/http"
	"time"
)

// Pede faz o pedido do ai_ask para o serviço de IA escolhido pela pessoa.
func Pede(url, chave string, corpo []byte) (int, []byte, error) {
	r, err := http.NewRequest("POST", url, bytes.NewReader(corpo))
	if err != nil {
		return 0, nil, err
	}
	r.Header.Set("Authorization", "Bearer "+chave)
	r.Header.Set("Content-Type", "application/json")
	c := http.Client{Timeout: 2 * time.Minute}
	q, err := c.Do(r)
	if err != nil {
		return 0, nil, err
	}
	defer q.Body.Close()
	b, err := io.ReadAll(io.LimitReader(q.Body, 8<<20))
	return q.StatusCode, b, err
}
