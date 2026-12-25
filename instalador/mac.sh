#!/bin/bash
# Cria Aiba-Mac.pkg e Macaco-Mac.pkg. Roda no Mac. Uso: instalador/mac.sh 2.1.0
set -euo pipefail
cd "$(dirname "$0")/.."
V=$1; T=$(mktemp -d); B="$T/bin"; mkdir -p saida "$B" "$T/raiz"
for p in aiba macaco; do lipo -create -output "$B/$p" "pronto/mac/$p-arm64" "pronto/mac/$p-amd64"; chmod 755 "$B/$p"; codesign -f -s - "$B/$p"; done
mkdir -p "$T/m.iconset"
for s in 16 32 128 256 512; do sips -z $s $s instalador/macaco.png --out "$T/m.iconset/icon_${s}x$s.png" >/dev/null; done
for s in 16 32 128 256; do d=$((s*2)); sips -z $d $d instalador/macaco.png --out "$T/m.iconset/icon_${s}x$s@2x.png" >/dev/null; done
iconutil -c icns "$T/m.iconset" -o "$T/macaco.icns"
janela(){ clang -fobjc-arc -O2 -Wall -arch arm64 -arch x86_64 -mmacosx-version-min=12.0 -framework Cocoa -framework WebKit "$@" cmd/macaco/mac/Macaco.m; }
janela -o "$B/janela"
[ -n "${PROVA:-}" ] && janela -DPROVA -o "$PROVA"
pacote(){ # nome titulo
  R="$T/raiz/$1"; mkdir -p "$R/usr/local/bin" "$R/usr/local/share/aiba"; cp "$B/aiba" "$R/usr/local/bin/aiba"; cp -R exemplos "$R/usr/local/share/aiba/"
  C=()
  if [ "$1" = Macaco ]; then
    A="$R/Applications/Macaco.app/Contents"; mkdir -p "$A/MacOS" "$A/Resources"; cp "$B/janela" "$A/MacOS/macaco"; cp "$B/macaco" "$A/MacOS/macaco-motor"; cp "$B/aiba" "$A/MacOS/"; cp "$T/macaco.icns" "$A/Resources/"
    cat > "$A/Info.plist" <<X
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict><key>CFBundleName</key><string>Macaco</string><key>CFBundleIdentifier</key><string>br.com.veigasoftwares.macaco</string><key>CFBundleExecutable</key><string>macaco</string><key>CFBundleIconFile</key><string>macaco</string><key>CFBundlePackageType</key><string>APPL</string><key>CFBundleShortVersionString</key><string>$V</string><key>CFBundleVersion</key><string>$V</string><key>LSMinimumSystemVersion</key><string>12.0</string><key>LSMultipleInstancesProhibited</key><true/><key>NSPrincipalClass</key><string>NSApplication</string><key>LSApplicationCategoryType</key><string>public.app-category.developer-tools</string><key>CFBundleDevelopmentRegion</key><string>pt-BR</string><key>CFBundleLocalizations</key><array><string>pt-BR</string></array><key>NSAppTransportSecurity</key><dict><key>NSAllowsLocalNetworking</key><true/><key>NSAllowsArbitraryLoadsInWebContent</key><true/></dict><key>NSDocumentsFolderUsageDescription</key><string>Para abrir os seus programas guardados em Documentos.</string><key>NSDesktopFolderUsageDescription</key><string>Para abrir a pasta que você escolheu na Mesa.</string><key>NSDownloadsFolderUsageDescription</key><string>Para abrir a pasta que você escolheu em Transferências.</string><key>CFBundleDocumentTypes</key><array><dict><key>CFBundleTypeName</key><string>Programa em Aiba</string><key>CFBundleTypeRole</key><string>Editor</string><key>LSHandlerRank</key><string>Owner</string><key>LSItemContentTypes</key><array><string>br.com.veigasoftwares.aiba</string></array></dict></array><key>UTExportedTypeDeclarations</key><array><dict><key>UTTypeIdentifier</key><string>br.com.veigasoftwares.aiba</string><key>UTTypeDescription</key><string>Programa em Aiba</string><key>UTTypeConformsTo</key><array><string>public.source-code</string></array><key>UTTypeTagSpecification</key><dict><key>public.filename-extension</key><array><string>aiba</string></array></dict></dict></array><key>NSHighResolutionCapable</key><true/></dict></plist>
X
    codesign -f -s - "$A/MacOS/aiba"; codesign -f -s - "$A/MacOS/macaco-motor"; codesign -f -s - "$R/Applications/Macaco.app"
    pkgbuild --analyze --root "$R" "$T/c.plist" >/dev/null; plutil -replace 0.BundleIsRelocatable -bool NO "$T/c.plist"; C=(--component-plist "$T/c.plist" --scripts "$T/s")
    mkdir -p "$T/s"
    # fecha o Macaco antigo antes de trocar, e abre o novo no fim
    printf '#!/bin/bash\npkill -f /Applications/Macaco.app/Contents/MacOS/ >/dev/null 2>&1\nexit 0\n' > "$T/s/preinstall"
    cat > "$T/s/postinstall" <<'X'
#!/bin/bash
u=$(stat -f %Su /dev/console)
if [ -n "$u" ] && [ "$u" != root ] && [ "$u" != loginwindow ]; then
  (sleep 2; launchctl asuser "$(id -u "$u")" sudo -u "$u" open /Applications/Macaco.app) >/dev/null 2>&1 </dev/null &
fi
exit 0
X
    chmod 755 "$T/s/"*
  fi
  id=$(echo "$1" | tr A-Z a-z)
  pkgbuild --root "$R" ${C[@]+"${C[@]}"} --identifier "br.com.veigasoftwares.$id.pkg" --version "$V" --install-location / "$T/$id.pkg"
  F="<h2>A Aiba foi instalada</h2><p>Abra o Terminal, escreva <b>aiba</b> e aperte Enter.</p>"
  [ "$1" = Macaco ] && F="<h2>O Macaco foi instalado</h2><p>Ele abre sozinho em alguns segundos. Depois, use o ícone do macaco na pasta Aplicativos.</p><p>Pode fechar esta janela.</p>"
  mkdir -p "$T/r-$id"; echo "<html><meta charset=utf-8><body style='font:14px -apple-system'>$F</body></html>" > "$T/r-$id/fim.html"
  cat > "$T/$id.xml" <<X
<?xml version="1.0" encoding="utf-8"?><installer-gui-script minSpecVersion="2"><title>$1 $V</title><conclusion file="fim.html" mime-type="text/html"/><options customize="never" require-scripts="false" hostArchitectures="arm64,x86_64"/><choices-outline><line choice="c"/></choices-outline><choice id="c"><pkg-ref id="br.com.veigasoftwares.$id.pkg"/></choice><pkg-ref id="br.com.veigasoftwares.$id.pkg" version="$V">$id.pkg</pkg-ref></installer-gui-script>
X
  productbuild --distribution "$T/$id.xml" --package-path "$T" --resources "$T/r-$id" "saida/$1-Mac.pkg"
}
pacote Aiba; pacote Macaco
