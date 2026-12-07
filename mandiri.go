package main

import (
	"fmt"
	"strings"
)

func ujiMandiri() int {
	fmt.Println("[unicorn] smoke test")
	tests := []struct {
		nama string
		cek  func() bool
	}{
		{"target Android Termux aarch64", func() bool { return targetDari("android", "arm64", true) == "android-termux-aarch64" }},
		{"target Linux x86_64", func() bool { return targetDari("linux", "amd64", false) == "linux-x86_64" }},
		{"region Indonesia", func() bool { return negaraDariLocale("id_ID.UTF-8") == "ID" && negaraDariZona("Asia/Jakarta") == "ID" }},
		{"hash SHA-256", func() bool { return hashSHA256Valid(strings.Repeat("a", 64)) && !hashSHA256Valid("rusak") }},
		{"blokir URL luar", func() bool { _, err := alamatPaket("https://contoh.invalid/paket.zip"); return err != nil }},
		{"blokir traversal", func() bool { _, err := alamatPaket("../keluar.zip"); return err != nil }},
	}
	gagal := 0
	for _, t := range tests {
		if t.cek() {
			fmt.Printf("   → %s...ok\n", t.nama)
		} else {
			fmt.Printf("   → %s...failed\n", t.nama)
			gagal++
		}
	}
	if gagal != 0 {
		fmt.Printf("   ✗ %d failed\n", gagal)
		return 1
	}
	fmt.Println("   ✓ pass all")
	return 0
}
