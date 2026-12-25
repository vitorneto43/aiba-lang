#!/bin/sh
# Instala na sua conta, sem senha de administrador. Para tirar: ./instalar.sh remover
cd "$(dirname "$0")" || exit 1
B="$HOME/.local/bin"; D="$HOME/.local/share/macaco"; A="$HOME/.local/share/applications/macaco.desktop"
if [ "$1" = remover ]; then rm -rf "$B/aiba" "$B/macaco" "$D" "$A"; echo "Removido."; exit 0; fi
mkdir -p "$B" && cp aiba "$B/aiba" || exit 1
if [ -f macaco ]; then mkdir -p "$D" "$(dirname "$A")"; cp macaco "$B/macaco"; cp macaco.png "$D/"; printf '[Desktop Entry]\nType=Application\nName=Macaco\nComment=IDE da linguagem Aiba\nExec="%s/macaco" %%f\nIcon=%s/macaco.png\nCategories=Development;IDE;\n' "$B" "$D" > "$A"; echo "Pronto. Procure por Macaco nos seus aplicativos."; else echo "Pronto. Escreva aiba no terminal."; fi
case ":$PATH:" in *":$B:"*) ;; *) echo "Falta um passo: ponha $B no PATH, ou saia e entre de novo na sua conta.";; esac
