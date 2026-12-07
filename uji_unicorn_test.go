package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func barisPaket(id, kategori, target, negara, bahasa, ragam, status string) Paket {
	return Paket{ID: id, Kategori: kategori, Target: target, Negara: negara, Bahasa: bahasa, Ragam: ragam, Status: status}
}

func TestBacaKatalogKosongValid(t *testing.T) {
	s, err := bacaKatalog(strings.NewReader(strings.Join(kolomKatalog, "\t") + "\n"))
	if err != nil || len(s) != 0 {
		t.Fatalf("hasil=%v err=%v", s, err)
	}
}

func TestBacaKatalogMenolakIDTraversal(t *testing.T) {
	row := "../../keluar\t1\tbibit\tandroid-termux-aarch64\tAsia\tID\tIndonesia\tbaku\tpaket.zip\t" + strings.Repeat("a", 64) + "\t12\tproprietary\tIndonesia\tVie\ttersedia\n"
	_, err := bacaKatalog(strings.NewReader(strings.Join(kolomKatalog, "\t") + "\n" + row))
	if err == nil {
		t.Fatal("id traversal harus ditolak")
	}
}

func TestBacaKatalogMenolakHashRusak(t *testing.T) {
	row := "id\t1\tbibit\tandroid-termux-aarch64\tAsia\tID\tIndonesia\tbaku\tpaket.zip\tburuk\t12\tproprietary\tIndonesia\tVie\ttersedia\n"
	_, err := bacaKatalog(strings.NewReader(strings.Join(kolomKatalog, "\t") + "\n" + row))
	if err == nil {
		t.Fatal("hash rusak harus ditolak")
	}
}

func TestPilihPaketMemprioritaskanNegaraDanRagam(t *testing.T) {
	p := []Paket{
		barisPaket("umum", "bibit", "android-termux-aarch64", "", "*", "*", "tersedia"),
		barisPaket("id-gaul", "bibit", "android-termux-aarch64", "ID", "Indonesia", "gaul", "tersedia"),
		barisPaket("id-baku", "bibit", "android-termux-aarch64", "ID", "Indonesia", "baku", "tersedia"),
	}
	got, ok := pilihPaket(p, "bibit", "android-termux-aarch64", "Indonesia", "baku", "ID", "Asia")
	if !ok || got.ID != "id-baku" {
		t.Fatalf("paket terpilih=%+v ok=%t", got, ok)
	}
}

func TestPaketBahasaBisaBersifatLintasTarget(t *testing.T) {
	semua := []Paket{barisPaket("bibit-global", "bibit", "*", "", "Indonesia", "baku", "tersedia")}
	if got, ok := pilihPaket(semua, "bibit", "android-termux-aarch64", "Indonesia", "baku", "ID", "Asia"); !ok || got.ID != "bibit-global" {
		t.Fatalf("paket universal=%+v ok=%t", got, ok)
	}
	dest := []Paket{barisPaket("dest-global", "dest", "*", "", "*", "*", "tersedia")}
	if _, ok := pilihPaket(dest, "dest", "android-termux-aarch64", "Indonesia", "baku", "ID", "Asia"); ok {
		t.Fatal("paket dest wajib cocok dengan target perangkat")
	}
}

func TestValidasiTargetMembacaTargetTerdaftar(t *testing.T) {
	teks := "target\tprofil_program\tstatus_uji\tarsitektur\nandroid-termux-aarch64\tgokil\tlulus\taarch64\nlinux-x86_64\tanjai\tlulus\tx86_64\n"
	if err := validasiTarget(teks, "android-termux-aarch64"); err != nil {
		t.Fatal(err)
	}
	belumLulus := "target\tprofil_program\tstatus_uji\tarsitektur\nandroid-termux-x86_64\tanjai\tdalam-pengujian\tx86_64\n"
	if err := validasiTarget(belumLulus, "android-termux-x86_64"); err == nil {
		t.Fatal("target yang masih dalam pengujian harus ditolak")
	}
	statusTidakDikenal := "target\tprofil_program\tstatus_uji\tarsitektur\nlinux-x86_64\tanjai\tbelum-tersedia\tx86_64\n"
	if err := validasiTarget(statusTidakDikenal, "linux-x86_64"); err == nil {
		t.Fatal("status target yang tidak dikenal harus ditolak")
	}
	if err := validasiTarget(teks, "android-armv7"); err == nil {
		t.Fatal("target yang tidak terdaftar harus ditolak")
	}
}

func TestTargetAndroidDanLinux(t *testing.T) {
	kasus := []struct{ os, arch string; termux bool; harapan string }{
		{"android", "arm64", true, "android-termux-aarch64"},
		{"android", "amd64", true, "android-termux-x86_64"},
		{"android", "amd64", false, "android-native-x86_64"},
		{"linux", "amd64", false, "linux-x86_64"},
		{"darwin", "arm64", false, ""},
	}
	for _, k := range kasus {
		if got := targetDari(k.os, k.arch, k.termux); got != k.harapan {
			t.Fatalf("target %s/%s termux=%t: got=%q want=%q", k.os, k.arch, k.termux, got, k.harapan)
		}
	}
}

func TestRegionLocaleDanZona(t *testing.T) {
	if got := negaraDariLocale("id_ID.UTF-8"); got != "ID" {
		t.Fatalf("locale=%s", got)
	}
	if got := negaraDariZona("Asia/Jakarta"); got != "ID" {
		t.Fatalf("zona=%s", got)
	}
	if got := bahasaDariLocale("id_ID.UTF-8"); got != "Indonesia" {
		t.Fatalf("bahasa=%s", got)
	}
}

func TestAturNegaraMemperbaruiBenua(t *testing.T) {
 w := Wilayah{Negara: "US", Benua: "Amerika Utara", Locale: "en_US.UTF-8"}
 got := aturNegara(w, " id ")
 if got.Negara != "ID" || got.Benua != "Asia" {
  t.Fatalf("wilayah setelah override=%+v", got)
 }
}

func TestAlamatPaketMenolakHostLainDanTraversal(t *testing.T) {
	for _, s := range []string{"https://evil.example/paket.zip", "../rahasia.zip", "/etc/passwd", "a\\b.zip"} {
		if _, err := alamatPaket(s); err == nil {
			t.Fatalf("alamat harus ditolak: %s", s)
		}
	}
	got, err := alamatPaket("Indonesia/bibit/baku/paket.zip")
	if err != nil || !strings.HasPrefix(got, alamatUniverse) {
		t.Fatalf("alamat=%q err=%v", got, err)
	}
}

func TestEkstrakZIPMenolakTraversal(t *testing.T) {
	base := t.TempDir()
	arsip := filepath.Join(base, "buruk.zip")
	f, err := os.Create(arsip)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	w, err := zw.Create("../keluar.txt")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = w.Write([]byte("jangan tulis"))
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	err = ekstrakZIP(arsip, filepath.Join(base, "hasil"))
	if err == nil {
		t.Fatal("arsip traversal harus ditolak")
	}
	if _, err := os.Stat(filepath.Join(base, "keluar.txt")); !os.IsNotExist(err) {
		t.Fatal("berkas lolos dari direktori")
	}
}

func TestEkstrakZIPMempertahankanIzinExecutable(t *testing.T) {
 base := t.TempDir()
 arsip := filepath.Join(base, "eksekusi.zip")
 f, err := os.Create(arsip)
 if err != nil { t.Fatal(err) }
 zw := zip.NewWriter(f)
 h := &zip.FileHeader{Name: "bin/unicorn"}
 h.SetMode(0755)
 w, err := zw.CreateHeader(h)
 if err != nil { t.Fatal(err) }
 if _, err := w.Write([]byte("#!/bin/sh\nexit 0\n")); err != nil { t.Fatal(err) }
 if err := zw.Close(); err != nil { t.Fatal(err) }
 if err := f.Close(); err != nil { t.Fatal(err) }
 tujuan := filepath.Join(base, "hasil")
 if err := ekstrakZIP(arsip, tujuan); err != nil { t.Fatal(err) }
 st, err := os.Stat(filepath.Join(tujuan, "bin", "unicorn"))
 if err != nil { t.Fatal(err) }
 if st.Mode().Perm() != 0755 { t.Fatalf("izin=%#o, ingin 0755", st.Mode().Perm()) }
}

func TestEkstrakZIPBerhasil(t *testing.T) {
	base := t.TempDir()
	arsip := filepath.Join(base, "baik.zip")
	f, _ := os.Create(arsip)
	zw := zip.NewWriter(f)
	w, _ := zw.Create("folder/isi.txt")
	_, _ = w.Write([]byte("aman"))
	_ = zw.Close()
	_ = f.Close()
	dst := filepath.Join(base, "hasil")
	if err := ekstrakZIP(arsip, dst); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dst, "folder", "isi.txt"))
	if err != nil || !bytes.Equal(b, []byte("aman")) {
		t.Fatalf("isi=%q err=%v", b, err)
	}
}

func TestBacaKatalogMenolakIDDuplikatDalamKategori(t *testing.T) {
	baris := "paket-sama\t1\tbibit\tandroid-termux-aarch64\tAsia\tID\tIndonesia\tbaku\tpaket.zip\t" + strings.Repeat("a", 64) + "\t12\tproprietary\tIndonesia\tVie\ttersedia\n"
	teks := strings.Join(kolomKatalog, "\t") + "\n" + baris + strings.Replace(baris, "\t1\t", "\t2\t", 1)
	if _, err := bacaKatalog(strings.NewReader(teks)); err == nil {
		t.Fatal("ID paket ganda dalam kategori yang sama harus ditolak")
	}
}

func TestValidasiTargetMenolakTargetDuplikat(t *testing.T) {
	teks := "target\tprofil_program\tstatus_uji\tarsitektur\n" +
		"android-termux-aarch64\tgokil\tlulus\taarch64\n" +
		"android-termux-aarch64\tgokil\tdalam-pengujian\taarch64\n"
	if err := validasiTarget(teks, "android-termux-aarch64"); err == nil {
		t.Fatal("target ganda dengan status bertentangan harus ditolak")
	}
}
