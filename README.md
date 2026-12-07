# VieUnicorn Installer

Installer resmi VieUnicorn. Repositori ini membangun dua target awal:

| Target | GOOS/GOARCH | Kegunaan |
|---|---|---|
| Linux x86-64 | `linux/amd64` | Host Linux 64-bit |
| Android ARM64 | `android/arm64` | Android ARM64, termasuk Termux |

## Mandat pengembangan\n\nMandat dan standar kerja **Unicorn AI Agent** untuk pengembangan VieUnicorn 26 tercatat di [AGEN-UNICORN-AI.md](AGEN-UNICORN-AI.md).\n\n## Ambil sumber dan bangun

Repositori ini memakai format objek Git SHA-256. Gunakan Git yang mendukung repositori SHA-256 dan sertakan opsi `--object-format=sha256` ketika meng-clone.

```sh
git clone --object-format=sha256 https://github.com/bahasaunicorn/installer-unicorn.git
cd installer-unicorn
go test ./...
go vet ./...
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o unicorn .
```

Untuk Android ARM64 dari host Go yang mendukung cross-build:

```sh
CGO_ENABLED=0 GOOS=android GOARCH=arm64 go build -trimpath -o unicorn-android-aarch64 .
```

GitHub Actions membangun dan menerbitkan artefak pemeriksaan untuk kedua target pada push ke `main` dan setiap pull request.

## Pasang bahasa

Jalankan `./unicorn` atau `./unicorn install`. Bahasa otomatis dibaca dari locale perangkat; negara dapat ditetapkan dengan `--negara ID` atau `UNIV_NEGARA=ID`. Pilihan bahasa, ragam, dan direktori dapat ditetapkan melalui opsi:

```sh
./unicorn install --bahasa Indonesia --ragam baku --negara ID
```

Pemetaan lokasi hanya memakai locale, properti locale Android, dan zona waktu perangkat. Installer tidak melakukan geolokasi IP.

## Sumber unduhan

Seluruh katalog dan paket diambil hanya dari:

`https://github.com/bahasaunicorn/unduhan-universe-`

Setiap baris katalog wajib memiliki target, bahasa/ragam, ukuran, dan SHA-256. Paket `bibit` dan `pustaka` boleh memakai target `*` bila benar-benar lintas arsitektur. Paket `dest` wajib menyebut target perangkat secara tepat. Installer menolak URL di luar repositori resmi, checksum/ukuran yang tidak cocok, serta ZIP dengan jalur traversal atau symlink.

**Status paket saat ini:** `katalog/katalog-paket.tsv` di Unduhan Universe masih hanya berisi header. Karena itu paket Bibit, Pustaka, dan `dest` belum dapat dipasang. Installer akan melaporkan `[belum tersedia]` sampai aset dan baris katalog resmi benar-benar diterbitkan; tidak ada paket contoh atau unduhan palsu.

## Perintah

- `./unicorn` atau `./unicorn install` — deteksi perangkat/region dan pasang paket tersedia.
- `./unicorn target` — tampilkan target perangkat yang terdeteksi.
- `./unicorn test` — uji mandiri fungsi deteksi dan validasi dasar.
- `./unicorn --version` — versi CLI.
- `./unicorn --help` — bantuan.

Lisensi dan hak distribusi mengikuti ketentuan pemegang hak proyek dan lisensi individual setiap paket. Tidak ada lisensi pihak ketiga yang diubah oleh installer ini.
