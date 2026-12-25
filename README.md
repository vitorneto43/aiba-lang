# Aiba

Uma linguagem de programação em português claro, com jeito de Python, feita para criar inteligência artificial.
Criada por Vitor, da [Veiga Softwares](https://www.veigasoftwares.com.br).

```
ai Atendente {
    learn ["quanto custa", "qual o preço", "onde fica", "qual o endereço"] ["preço", "preço", "lugar", "lugar"]
}

print Atendente "me fala o preço"     # preço
```

**AI é AIBA.** A linguagem se chama Aiba, e a IDE dela se chama **Macaco** 🐒.

- **Testar agora, até no celular:** https://www.veigasoftwares.com.br/aiba/ide/
- **Baixar a Aiba:** https://www.veigasoftwares.com.br/aiba/
- **Baixar o Macaco:** https://www.veigasoftwares.com.br/ide/ (já vem com a Aiba)

## O que ela tem

- **IA dentro da linguagem.** O bloco `ai` treina redes neurais e IAs que leem textos, prevê números e aprende com imagens simples, sem instalar nada.
- **Bibliotecas do Python.** `import python.numpy as np` funciona. Com o PyTorch, ela usa a placa de vídeo.
- **Pacotes, ambientes e versões**, como no Anaconda.
- **Escrita leve.** `soma 2 3` ou `soma(2, 3)`: os dois jeitos funcionam. Os blocos ficam entre `{ }`.
- **Erros explicados em português**, com a linha e uma dica.
- **Um arquivo só.** O motor é feito em Go, sem dependências, e roda também no navegador.

```
aiba programa.aiba
aiba pacote instalar dinheiro
aiba python instalar numpy
aiba ambiente criar loja --aiba 2.1.0
aiba ajuda
```

## Crie uma biblioteca

1. No Macaco, escolha **Criar um pacote**. No terminal, `aiba pacote criar meu_pacote`.
2. Envie para o GitHub, em um repositório aberto. O `aiba.json` diz o nome, a versão e os arquivos.
3. Pronto: qualquer pessoa instala com `aiba pacote instalar usuario/repositorio`, ou `usuario/repositorio/pasta`.
4. Para entrar na lista oficial, [abra um pedido](https://github.com/vitorneto43/aiba-lang/issues/new?title=Novo%20pacote%3A%20).

As bibliotecas oficiais ficam em [loja/pacotes](loja/pacotes) e são bons exemplos. Se o pacote usa o Python, diga quais bibliotecas em `"python": ["numpy"]`.

## Crie um plugin do Macaco

Escolha **Criar um plugin** no Macaco. Em Aiba, o programa recebe o texto marcado no `input()` e o que ele mostrar entra no lugar. Em JavaScript, há o objeto `aiba`:

| Para | Use |
| --- | --- |
| Criar um comando | `aiba.comando('Título', fazer, {tecla: 'Ctrl-Alt-1'})` |
| Ler e mudar o código | `aiba.texto()`, `aiba.selecao()`, `aiba.trocaTexto(t)`, `aiba.trocaSelecao(t)` |
| Mostrar um painel | escreva em `document.body` e chame `aiba.painel('Título')` |
| Avisar e perguntar | `aiba.avisa(t)`, `await aiba.pergunta('Título', 'valor')`, `aiba.barra(t)` |
| Reagir | `aiba.quando('mudou', f)`, e também `salvou`, `rodou` e `abriu` |
| Temas e frases | `aiba.tema(nome, cores)`, `aiba.frases([{nome, texto, explica}])` |
| Guardar algo | `aiba.guarda('chave', valor)`, `await aiba.pega('chave')` |
| Arquivos do projeto | `aiba.arquivos.lista()`, `.le(p)`, `.grava(p, t)`, com `"permissoes": ["arquivos"]` |

O plugin roda isolado. Para usar a internet, peça `"permissoes": ["internet"]`. Exemplos em [loja/plugins](loja/plugins).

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

O bloco `ai` treina redes pequenas, no processador. Para redes grandes, use o PyTorch pelo Python ou o pacote `cerebro`. O Python precisa estar instalado no computador e não funciona na versão do navegador. `generate_image`, `vision_detect`, `train_distributed` e `execute_remote` avisam que ainda não existem. O `nlp_sentiment` usa uma lista de palavras em português, então erra ironia.

Quando passar valores sem parênteses, `f a -1` é a conta `f(a - 1)`, e `f -1` passa o número -1. Em caso de dúvida, use parênteses.

## Para quem quer mexer no código

Precisa do Go 1.24 ou mais novo e do Node.

```
go run ./cmd/aiba exemplos/03-primeira-ia.aiba
./montar.sh       # monta a IDE e roda os testes
go run ./cmd/macaco
```

Para lançar uma versão nova: mude o número em `motor/versao.go`, `ide/web/nucleo.js` e `versao.json` e envie para o `main`. O GitHub monta os instaladores, testa em Windows, Mac e Linux e publica o lançamento.

| Pasta | O que é |
| --- | --- |
| `motor/` | a linguagem: leitura, execução e IA |
| `ide/web/` | as telas do Macaco |
| `pacote/`, `loja/` | pacotes, ambientes, versões e o catálogo |
| `instalador/` | os instaladores e a prova deles |
| `sessao/`, `local/` | a ligação entre o motor e a IDE |
| `cmd/` | os programas: `aiba`, `macaco` e o motor do navegador |
| `antigo/` | a primeira versão, de 2025, em Python. Fica como história e não funciona. |

Licença MIT. O editor de texto do Macaco usa o [CodeMirror](https://codemirror.net/5/), também MIT.
