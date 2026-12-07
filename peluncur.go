package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	alamatUniverse = "https://raw.githubusercontent.com/bahasaunicorn/unduhan-universe-/main/"
	versiKatalog   = "katalog/katalog-paket.tsv"
	versiTarget    = "katalog/target-paket.tsv"
)

var versi = "dev"

func main() { os.Exit(jalankan(os.Args[1:])) }

func jalankan(args []string) int {
	if len(args) == 0 {
		return pasang(nil)
	}
	switch args[0] {
	case "install", "pasang":
		return pasang(args[1:])
	case "--version", "-V", "versi":
		fmt.Printf("VieUnicorn Installer %s (%s/%s)\n", versi, runtime.GOOS, runtime.GOARCH)
		return 0
	case "--help", "-h", "help", "bantuan":
		bantuan()
		return 0
	case "target":
		p := deteksiPerangkat()
		fmt.Printf("target=%s os=%s arch=%s termux=%t\n", p.Target, p.OS, p.Arsitektur, p.Termux)
		return 0
	case "test", "uji":
		return ujiMandiri()
	default:
		fmt.Fprintf(os.Stderr, "[gagal] perintah tidak dikenal: %s\n", args[0])
		bantuan()
		return 2
	}
}

func bantuan() {
	fmt.Println("VieUnicorn Installer")
	fmt.Println("Pemakaian: unicorn [install|test|target|--version|--help]")
	fmt.Println("Opsi install: --bahasa NAMA --ragam baku|gaul --negara ID --direktori JALUR")
	fmt.Println("Unduhan paket hanya dari github.com/bahasaunicorn/unduhan-universe-.")
}

func pasang(args []string) int {
	fs := flag.NewFlagSet("install", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	bahasaFlag := fs.String("bahasa", "", "bahasa paket")
	ragamFlag := fs.String("ragam", "", "baku atau gaul")
	negaraFlag := fs.String("negara", "", "kode negara ISO-3166-1 alpha-2")
	direktoriFlag := fs.String("direktori", direktoriBawaan(), "direktori pemasangan")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *ragamFlag != "" && *ragamFlag != "baku" && *ragamFlag != "gaul" {
		fmt.Fprintln(os.Stderr, "[gagal] ragam harus baku atau gaul")
		return 2
	}

	fmt.Println("[unicorn] start")
	perangkat := deteksiPerangkat()
	wilayah := deteksiWilayah()
	if *negaraFlag != "" {
		wilayah.Negara = strings.ToUpper(strings.TrimSpace(*negaraFlag))
	}
	bahasa := *bahasaFlag
	if bahasa == "" {
		bahasa = bahasaDariLocale(wilayah.Locale)
	}
	if bahasa == "" {
		bahasa = bahasaDariNegara(wilayah.Negara)
	}
	ragam := *ragamFlag
	if ragam == "" {
		ragam = "baku"
	}

	if wilayah.Negara == "" {
		fmt.Println("[cek] your location (locale/region)...unknown")
	} else {
		fmt.Printf("[cek] your location (locale/region)...%s\n", wilayah.Negara)
	}
	if perangkat.Target == "" {
		fmt.Printf("[cek] your device...unsupported (%s/%s)\n", perangkat.OS, perangkat.Arsitektur)
		return 2
	}
	fmt.Printf("[cek] your device...ok (%s)\n", perangkat.Target)
	fmt.Println("   ✓ complete")

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	klien := &http.Client{Timeout: 30 * time.Second}
	fmt.Print("[download] target catalog...")
	teksTarget, err := ambilTeks(ctx, klien, alamatUniverse+versiTarget, 2<<20)
	if err != nil {
		fmt.Println("failed")
		fmt.Fprintf(os.Stderr, "[gagal] target catalog: %v\n", err)
		return 3
	}
	if err := validasiTarget(teksTarget, perangkat.Target); err != nil {
		fmt.Println("failed")
		fmt.Fprintf(os.Stderr, "[gagal] %v\n", err)
		return 3
	}
	fmt.Println("ok")

	fmt.Print("[download] package catalog...")
	teksPaket, err := ambilTeks(ctx, klien, alamatUniverse+versiKatalog, 4<<20)
	if err != nil {
		fmt.Println("failed")
		fmt.Fprintf(os.Stderr, "[gagal] package catalog: %v\n", err)
		return 3
	}
	paket, err := bacaKatalog(strings.NewReader(teksPaket))
	if err != nil {
		fmt.Println("failed")
		fmt.Fprintf(os.Stderr, "[gagal] package catalog: %v\n", err)
		return 3
	}
	fmt.Println("ok")

	adaGagal := false
	for _, kategori := range []string{"bibit", "pustaka", "dest"} {
		p, ok := pilihPaket(paket, kategori, perangkat.Target, bahasa, ragam, wilayah.Negara, wilayah.Benua)
		if !ok {
			fmt.Printf("[belum tersedia] %s (%s/%s/%s)\n", kategori, perangkat.Target, bahasaLabel(bahasa), ragam)
			adaGagal = true
			continue
		}
		fmt.Printf("[download] %s...", kategori)
		if err := pasangPaket(ctx, klien, p, *direktoriFlag); err != nil {
			fmt.Println("failed")
			fmt.Fprintf(os.Stderr, "[gagal] %s: %v\n", kategori, err)
			adaGagal = true
			continue
		}
		fmt.Println("ok")
	}
	if adaGagal {
		fmt.Println("[unicorn] installation incomplete — no missing package was fabricated")
		return 4
	}
	fmt.Println("   ✓ language and target packages have been installed.")
	return 0
}

func direktoriBawaan() string {
	if v := os.Getenv("UNIV_HOME"); v != "" {
		return v
	}
	h, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".", ".vieunicorn")
	}
	return filepath.Join(h, ".vieunicorn")
}

func ambilTeks(ctx context.Context, klien *http.Client, alamat string, batas int64) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, alamat, nil)
	if err != nil {
		return "", err
	}
	resp, err := klien.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %s", resp.Status)
	}
	b, err := ioReadAllLimit(resp.Body, batas)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
