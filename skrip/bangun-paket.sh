#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 2 ]]; then
  printf 'Pemakaian: bash skrip/bangun-paket.sh <arsitektur-deb> <arsitektur-go>\n' >&2
  exit 2
fi

arsitektur_deb="$1"
arsitektur_go="$2"
case "$arsitektur_deb:$arsitektur_go" in
  aarch64:arm64|x86_64:amd64) ;;
  *) printf '[gagal] pasangan arsitektur tidak didukung: %s/%s\n' "$arsitektur_deb" "$arsitektur_go" >&2; exit 2 ;;
esac

versi="${VERSI_PAKET:-0.1.0}"
akar="keluaran/paket-${arsitektur_deb}"
biner="keluaran/unicorn-android-${arsitektur_deb}"

mkdir -p keluaran
CGO_ENABLED=0 GOOS=android GOARCH="$arsitektur_go" go build -trimpath -ldflags="-s -w -buildid= -X main.versi=${versi}" -o "$biner" .
rm -rf "$akar"
mkdir -p "$akar/DEBIAN" "$akar/data/data/com.termux/files/usr/bin"
install -m 0755 "$biner" "$akar/data/data/com.termux/files/usr/bin/unicorn"
cat > "$akar/DEBIAN/control" <<EOF
Package: unicorn26
Version: ${versi}
Architecture: ${arsitektur_deb}
Maintainer: BahasaUnicorn
Section: utils
Priority: optional
Description: Pemasang VieUnicorn 26 untuk Termux
 CLI native Android untuk memasang paket VieUnicorn.
EOF

# dpkg-deb menolak direktori berizin 0700 (umask Termux dapat terlalu ketat).
find "$akar" -type d -exec chmod 0755 {} +
chmod 0644 "$akar/DEBIAN/control"

dpkg-deb --root-owner-group --build "$akar" "keluaran/unicorn26_${versi}_${arsitektur_deb}.deb"
dpkg-deb --info "keluaran/unicorn26_${versi}_${arsitektur_deb}.deb"
dpkg-deb --contents "keluaran/unicorn26_${versi}_${arsitektur_deb}.deb"
sha256sum "keluaran/unicorn26_${versi}_${arsitektur_deb}.deb" > "keluaran/unicorn26_${versi}_${arsitektur_deb}.deb.sha256"
printf '[berhasil] paket dibuat: keluaran/unicorn26_%s_%s.deb\n' "$versi" "$arsitektur_deb"
