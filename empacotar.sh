#!/bin/sh
# Cria os arquivos para baixar em baixar/. Uso: ./empacotar.sh
set -e
cd "$(dirname "$0")"
./montar.sh
D="$PWD/baixar"; rm -rf "$D"; mkdir -p "$D"
T=$(mktemp -d)
faz(){ # sistema processador nome extensão opções
  P="$T/$3/Aiba"; mkdir -p "$P"
  CGO_ENABLED=0 GOOS=$1 GOARCH=$2 go build -trimpath -ldflags="-s -w" -o "$P/aiba$4" ./cmd/aiba
  CGO_ENABLED=0 GOOS=$1 GOARCH=$2 go build -trimpath -ldflags="-s -w $5" -o "$P/aiba-ide$4" ./cmd/aiba-ide
  cp LEIA-ME.txt "$P/"; cp -r exemplos "$P/"
  if [ "$1" = darwin ]; then
    A="$P/Aiba.app/Contents"; mkdir -p "$A/MacOS"; mv "$P/aiba-ide" "$A/MacOS/aiba-ide"
    cat > "$A/Info.plist" <<X
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict><key>CFBundleName</key><string>Aiba</string><key>CFBundleIdentifier</key><string>br.com.veigasoftwares.aiba</string><key>CFBundleExecutable</key><string>aiba-ide</string><key>CFBundlePackageType</key><string>APPL</string><key>CFBundleShortVersionString</key><string>2.0.0</string><key>LSMinimumSystemVersion</key><string>11.0</string></dict></plist>
X
  fi
  (cd "$T/$3" && zip -qr9 "$D/$3.zip" Aiba)
}
faz windows amd64 aiba-windows .exe "-H=windowsgui"
faz darwin arm64 aiba-mac-apple "" ""
faz darwin amd64 aiba-mac-intel "" ""
faz linux amd64 aiba-linux "" ""
rm -rf "$T"; (cd "$D" && sha256sum *.zip > sha256.txt); ls -la "$D"
