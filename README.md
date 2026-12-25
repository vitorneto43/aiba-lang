# Aiba

Uma linguagem de programação em português claro, com jeito de Python, feita para criar inteligência artificial.
Criada por Vitor, da [Veiga Softwares](https://www.veigasoftwares.com.br).

```
ai Atendente {
    learn ["quanto custa", "qual o preço", "onde fica", "qual o endereço"] ["preço", "preço", "lugar", "lugar"]
}

print Atendente "me fala o preço"     # preço
```

- **Testar agora, até no celular:** https://www.veigasoftwares.com.br/aiba/ide/
- **Baixar para Windows, Mac e Linux:** https://www.veigasoftwares.com.br/aiba/

## O que ela tem

- **IA dentro da linguagem.** O bloco `ai` treina redes neurais e IAs que leem textos, prevê números, separa em grupos e aprende com imagens simples. Não precisa instalar nenhuma biblioteca.
- **Escrita leve.** `soma 2 3` ou `soma(2, 3)`: os dois jeitos funcionam. Os blocos ficam entre `{ }`.
- **Erros explicados em português**, com a linha e uma dica.
- **IDE própria**, com cores, completar, passo a passo, gráficos, guia e um assistente que escreve a IA a partir dos seus exemplos.
- **Um arquivo só.** O motor é feito em Go, sem dependências, e roda também no navegador.

## Um passeio rápido

```
class Pessoa {
    def __init__ nome idade {
        self.nome = nome
        self.idade = idade
    }

    def saudacao {
        return "Olá, eu sou " + self.nome
    }
}

pessoa1 = Pessoa "AIBA" 1
print pessoa1.saudacao
```

```
ai Flor {
    learn medidas nomes
    layers 8 8       # camadas de neurônios
    epochs 300       # quantas vezes estuda
    test 0.2         # 20% dos exemplos ficam para a prova
    show True
}
print Flor
plot Flor.loss "O erro caindo"
Flor.save "flor.json"
```

| Para | Use |
| --- | --- |
| Criar e usar IA | `ai Nome { learn x y }`, `ai_train`, `ai_predict`, `ai_chances`, `ai_test`, `ai_split` |
| Guardar a IA | `Nome.save "arquivo.json"`, `load_model "arquivo.json"` |
| Textos | `nlp_sentiment`, `nlp_tokenize`, `nlp_similar`, `ai_search`, `nlp_generate_text` |
| Grupos e imagens | `ai_group`, `image_read` |
| Tabelas e gráficos | `read_csv`, `column`, `plot`, `bars`, `scatter` |
| IA da internet | `ai_ask`, com a sua chave em `AIBA_AI_KEY` e o modelo em `AIBA_AI_MODEL` (só na versão baixada) |
| Módulos | `math`, `random`, `time`, `json` e os seus arquivos `.aiba` |

Mais em [exemplos/](exemplos).

## O que ela ainda não faz

As IAs treinadas na Aiba são pequenas: ótimas para aprender, classificar textos, prever números e separar dados. Ela não treina modelos do tamanho do ChatGPT, não usa placa de vídeo e não cria imagens. `generate_image`, `vision_detect`, `train_distributed` e `execute_remote` avisam que ainda não existem. O `nlp_sentiment` usa uma lista de palavras em português, então erra ironia.

Quando passar valores sem parênteses, `f a -1` é a conta `f(a - 1)`, e `f -1` passa o número -1. Em caso de dúvida, use parênteses.

## Para quem quer mexer no código

Precisa do Go 1.24 ou mais novo e do Node.

```
go run ./cmd/aiba exemplos/03-primeira-ia.aiba
./montar.sh       # monta a IDE e roda os testes
./empacotar.sh    # cria os arquivos para baixar
```

| Pasta | O que é |
| --- | --- |
| `motor/` | a linguagem: leitura, execução e IA |
| `ide/web/` | as telas da IDE |
| `sessao/`, `local/` | a ligação entre o motor e a IDE |
| `cmd/` | os programas: `aiba`, `aiba-ide` e o motor do navegador |
| `antigo/` | a primeira versão, de 2025, em Python. Fica como história e não funciona. |

Licença MIT.
