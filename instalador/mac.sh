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
pacote(){ # nome titulo
  R="$T/raiz/$1"; mkdir -p "$R/usr/local/bin" "$R/usr/local/share/aiba"; cp "$B/aiba" "$R/usr/local/bin/aiba"; cp -R exemplos "$R/usr/local/share/aiba/"
  C=()
  if [ "$1" = Macaco ]; then
    A="$R/Applications/Macaco.app/Contents"; mkdir -p "$A/MacOS" "$A/Resources"; cp "$B/macaco" "$B/aiba" "$A/MacOS/"; cp "$T/macaco.icns" "$A/Resources/"
    cat > "$A/Info.plist" <<X
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict><key>CFBundleName</key><string>Macaco</string><key>CFBundleIdentifier</key><string>br.com.veigasoftwares.macaco</string><key>CFBundleExecutable</key><string>macaco</string><key>CFBundleIconFile</key><string>macaco</string><key>CFBundlePackageType</key><string>APPL</string><key>CFBundleShortVersionString</key><string>$V</string><key>CFBundleVersion</key><string>$V</string><key>LSMinimumSystemVersion</key><string>12.0</string><key>LSUIElement</key><true/><key>NSHighResolutionCapable</key><true/></dict></plist>
X
    codesign -f -s - "$A/MacOS/aiba"; codesign -f -s - "$R/Applications/Macaco.app"
    pkgbuild --analyze --root "$R" "$T/c.plist" >/dev/null; plutil -replace 0.BundleIsRelocatable -bool NO "$T/c.plist"; C=(--component-plist "$T/c.plist")
  fi
  id=$(echo "$1" | tr A-Z a-z)
  pkgbuild --root "$R" ${C[@]+"${C[@]}"} --identifier "br.com.veigasoftwares.$id.pkg" --version "$V" --install-location / "$T/$id.pkg"
  cat > "$T/$id.xml" <<X
<?xml version="1.0" encoding="utf-8"?><installer-gui-script minSpecVersion="2"><title>$1 $V</title><options customize="never" require-scripts="false" hostArchitectures="arm64,x86_64"/><choices-outline><line choice="c"/></choices-outline><choice id="c"><pkg-ref id="br.com.veigasoftwares.$id.pkg"/></choice><pkg-ref id="br.com.veigasoftwares.$id.pkg" version="$V">$id.pkg</pkg-ref></installer-gui-script>
X
  productbuild --distribution "$T/$id.xml" --package-path "$T" "saida/$1-Mac.pkg"
}
pacote Aiba; pacote Macaco
