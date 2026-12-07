package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type Paket struct {
	ID, Versi, Kategori, Target, Benua, Negara, Bahasa, Ragam   string
	URL, SHA256, Lisensi, BahasaPengguna, BahasaProgram, Status string
	Ukuran                                                      int64
}

var kolomKatalog = []string{"id", "versi", "kategori", "target", "benua", "negara", "bahasa", "ragam", "url", "sha256", "ukuran_byte", "lisensi", "bahasa_pengguna", "bahasa_program", "status"}

func bacaKatalog(r io.Reader) ([]Paket, error) {
	cr := csv.NewReader(r)
	cr.Comma = '\t'
	cr.FieldsPerRecord = len(kolomKatalog)
	cr.TrimLeadingSpace = false
	header, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("header tidak dapat dibaca: %w", err)
	}
	for i, want := range kolomKatalog {
		if strings.TrimSpace(header[i]) != want {
			return nil, fmt.Errorf("kolom %d harus %q, ditemukan %q", i+1, want, header[i])
		}
	}
	var hasil []Paket
	ids := make(map[string]struct{})
	for baris := 2; ; baris++ {
		rek, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("baris %d: %w", baris, err)
		}
		if strings.TrimSpace(strings.Join(rek, "")) == "" {
			continue
		}
		p := Paket{ID: rek[0], Versi: rek[1], Kategori: strings.ToLower(rek[2]), Target: rek[3], Benua: rek[4], Negara: strings.ToUpper(rek[5]), Bahasa: rek[6], Ragam: strings.ToLower(rek[7]), URL: rek[8], SHA256: strings.ToLower(rek[9]), Lisensi: rek[11], BahasaPengguna: rek[12], BahasaProgram: rek[13], Status: strings.ToLower(rek[14])}
		ukuran, err := strconv.ParseInt(rek[10], 10, 64)
		if err != nil || ukuran <= 0 {
			return nil, fmt.Errorf("baris %d: ukuran_byte tidak valid", baris)
		}
		p.Ukuran = ukuran
		if p.ID == "" || p.Versi == "" || p.Target == "" || p.URL == "" {
			return nil, fmt.Errorf("baris %d: metadata wajib kosong", baris)
		}
		if !idPaketValid(p.ID) {
			return nil, fmt.Errorf("baris %d: id paket tidak aman", baris)
		}
		kunciID := p.Kategori + "\x00" + p.ID
		if _, ada := ids[kunciID]; ada {
			return nil, fmt.Errorf("baris %d: id paket duplikat dalam kategori %s: %s", baris, p.Kategori, p.ID)
		}
		ids[kunciID] = struct{}{}
		if !hashSHA256Valid(p.SHA256) {
			return nil, fmt.Errorf("baris %d: SHA-256 tidak valid", baris)
		}
		if p.Kategori != "bibit" && p.Kategori != "pustaka" && p.Kategori != "dest" {
			return nil, fmt.Errorf("baris %d: kategori tidak dikenal: %s", baris, p.Kategori)
		}
		hasil = append(hasil, p)
	}
	return hasil, nil
}

func pilihPaket(semua []Paket, kategori, target, bahasa, ragam, negara, benua string) (Paket, bool) {
	var terbaik Paket
	skorTerbaik := -1
	for _, p := range semua {
		if p.Kategori != kategori || (p.Target != target && p.Target != "*") {
			continue
		}
		if kategori == "dest" && p.Target != target {
			continue
		}
		if p.Status != "tersedia" && p.Status != "rilis" && p.Status != "siap-unduh" {
			continue
		}
		if p.Bahasa != "" && p.Bahasa != "*" && p.Bahasa != bahasa {
			continue
		}
		if p.Ragam != "" && p.Ragam != "*" && p.Ragam != ragam {
			continue
		}
		if p.Negara != "" && p.Negara != "*" && p.Negara != negara {
			continue
		}
		if p.Benua != "" && p.Benua != "*" && p.Benua != benua {
			continue
		}
		skor := 0
		if p.Target == target {
			skor += 16
		}
		if p.Bahasa == bahasa && bahasa != "" {
			skor += 8
		}
		if p.Ragam == ragam && ragam != "" {
			skor += 4
		}
		if p.Negara == negara && negara != "" {
			skor += 2
		}
		if p.Benua == benua && benua != "" {
			skor++
		}
		if skor > skorTerbaik || (skor == skorTerbaik && p.ID < terbaik.ID) {
			terbaik, skorTerbaik = p, skor
		}
	}
	return terbaik, skorTerbaik >= 0
}

func validasiTarget(teks, target string) error {
	cr := csv.NewReader(strings.NewReader(teks))
	cr.Comma = '\t'
	cr.FieldsPerRecord = 4
	h, err := cr.Read()
	if err != nil {
		return fmt.Errorf("target catalog rusak: %w", err)
	}
	want := []string{"target", "profil_program", "status_uji", "arsitektur"}
	for i := range want {
		if h[i] != want[i] {
			return fmt.Errorf("header target tidak cocok")
		}
	}

	statusTarget := ""
	ditemukan := false
	terdaftar := make(map[string]struct{})
	for baris := 2; ; baris++ {
		r, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("baris target %d: %w", baris, err)
		}
		nama := strings.TrimSpace(r[0])
		if nama == "" {
			return fmt.Errorf("baris target %d: nama target kosong", baris)
		}
		if _, ada := terdaftar[nama]; ada {
			return fmt.Errorf("baris target %d: target %s terdaftar lebih dari sekali", baris, nama)
		}
		terdaftar[nama] = struct{}{}
		if nama == target {
			ditemukan = true
			statusTarget = strings.ToLower(strings.TrimSpace(r[2]))
		}
	}
	if !ditemukan {
		return fmt.Errorf("target %s belum terdaftar di Unduhan Universe", target)
	}
	if statusTarget != "lulus" {
		return fmt.Errorf("target %s belum lulus pengujian (status: %s)", target, statusTarget)
	}
	return nil
}

func hashSHA256Valid(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, c := range s {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

func idPaketValid(s string) bool {
	if len(s) == 0 || len(s) > 100 {
		return false
	}
	for i, c := range s {
		aman := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_' || (i > 0 && c == '.')
		if !aman {
			return false
		}
	}
	return true
}
