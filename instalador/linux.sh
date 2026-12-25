#!/bin/bash
# Cria os .deb e os .tar.gz do Linux. Uso: instalador/linux.sh 2.1.0
set -euo pipefail
cd "$(dirname "$0")/.."
V=$1; T=$(mktemp -d); mkdir -p saida
ficha(){ mkdir -p "$1/DEBIAN"; printf 'Package: %s\nVersion: %s\nArchitecture: amd64\nMaintainer: Veiga Softwares <veiganeto46@gmail.com>\nHomepage: https://www.veigasoftwares.com.br\nSection: devel\nPriority: optional\n%sDescription: %s\n' "$2" "$V" "$4" "$3" > "$1/DEBIAN/control"; }
A="$T/a"; mkdir -p "$A/usr/bin" "$A/usr/share/aiba"; install -m755 pronto/linux/aiba "$A/usr/bin/aiba"; cp -r exemplos "$A/usr/share/aiba/"; ficha "$A" aiba "Linguagem de programacao em portugues para criar IA" ""
M="$T/m"; mkdir -p "$M/opt/macaco" "$M/usr/bin" "$M/usr/share/applications" "$M/usr/share/icons/hicolor/512x512/apps" "$M/usr/share/icons/hicolor/scalable/apps" "$M/usr/share/mime/packages"
install -m755 pronto/linux/aiba pronto/linux/macaco "$M/opt/macaco/"; ln -s /opt/macaco/macaco "$M/usr/bin/macaco"; cp instalador/macaco.png "$M/usr/share/icons/hicolor/512x512/apps/"; cp ide/web/marca.svg "$M/usr/share/icons/hicolor/scalable/apps/macaco.svg"
cat > "$M/usr/share/applications/macaco.desktop" <<X
[Desktop Entry]
Type=Application
Name=Macaco
Comment=IDE da linguagem Aiba
Exec=/opt/macaco/macaco %f
Icon=macaco
Categories=Development;IDE;
MimeType=text/x-aiba;
X
echo '<?xml version="1.0"?><mime-info xmlns="http://www.freedesktop.org/standards/shared-mime-info"><mime-type type="text/x-aiba"><comment>Programa em Aiba</comment><sub-class-of type="text/plain"/><glob pattern="*.aiba"/></mime-type></mime-info>' > "$M/usr/share/mime/packages/macaco.xml"
ficha "$M" macaco "Macaco, a IDE da linguagem Aiba" $'Recommends: chromium | google-chrome-stable | microsoft-edge-stable | www-browser\n'
printf '#!/bin/sh\ncommand -v aiba >/dev/null 2>&1 || ln -sf /opt/macaco/aiba /usr/local/bin/aiba\nupdate-mime-database /usr/share/mime 2>/dev/null; update-desktop-database 2>/dev/null; exit 0\n' > "$M/DEBIAN/postinst"
printf '#!/bin/sh\n[ "$(readlink /usr/local/bin/aiba)" = /opt/macaco/aiba ] && rm -f /usr/local/bin/aiba; exit 0\n' > "$M/DEBIAN/prerm"; chmod 755 "$M/DEBIAN/"p*
dpkg-deb --root-owner-group -Zxz -b "$A" saida/Aiba-Linux.deb; dpkg-deb --root-owner-group -Zxz -b "$M" saida/Macaco-Linux.deb
# para os outros Linux: extrair e rodar ./instalar.sh
for n in Aiba Macaco; do D="$T/t/$n"; mkdir -p "$D"; install -m755 pronto/linux/aiba "$D/"; cp -r exemplos "$D/"; [ $n = Macaco ] && install -m755 pronto/linux/macaco instalador/macaco.png "$D/"; install -m755 instalador/instalar.sh "$D/"; tar -C "$T/t" --owner=0 --group=0 -czf "saida/$n-Linux.tar.gz" $n; done
