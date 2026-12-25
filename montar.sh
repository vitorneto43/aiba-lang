#!/bin/sh
# Monta tudo: IDE do navegador, programas para baixar e testes. Precisa só do Go (1.24 ou mais novo) e do Node.
set -e
cd "$(dirname "$0")"
go vet ./motor ./sessao ./local ./cmd/aiba ./cmd/aiba-ide
node -e '
const fs=require("fs");const e=fs.readdirSync("exemplos").filter(f=>f.endsWith(".aiba")).sort().map(f=>[f.replace(/^\d+-/,""),fs.readFileSync("exemplos/"+f,"utf8")]);
fs.writeFileSync("ide/web/exemplos.js","const EXEMPLOS="+JSON.stringify(e)+";\n")'
GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o /tmp/aiba.wasm ./cmd/web
gzip -9 -n -c /tmp/aiba.wasm > ide/web/aiba.wasm.gz
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" ide/web/
go test ./...
