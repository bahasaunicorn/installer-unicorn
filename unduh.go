package main

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
)

const batasPaket = int64(1 << 30)

func alamatPaket(rel string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(rel))
	if err != nil {
		return "", err
	}
	if u.IsAbs() {
		awalan := "/bahasaunicorn/unduhan-universe-/main/"
		if u.Scheme != "https" || u.Host != "raw.githubusercontent.com" || !strings.HasPrefix(u.Path, awalan) || u.RawQuery != "" || u.Fragment != "" || path.Clean(u.Path) != strings.TrimSuffix(u.Path, "/") {
			return "", fmt.Errorf("URL paket harus berasal dari jalur resmi Unduhan Universe")
		}
		return u.String(), nil
	}
	if strings.Contains(rel, "\\") || strings.HasPrefix(rel, "/") {
		return "", fmt.Errorf("jalur paket tidak aman")
	}
	bersih := path.Clean(rel)
	if bersih == "." || bersih == ".." || strings.HasPrefix(bersih, "../") {
		return "", fmt.Errorf("jalur paket keluar dari repositori")
	}
	return alamatUniverse + bersih, nil
}

func pasangPaket(ctx context.Context, klien *http.Client, p Paket, akar string) error {
	alamat, err := alamatPaket(p.URL)
	if err != nil {
		return err
	}
	if p.Ukuran > batasPaket {
		return fmt.Errorf("ukuran paket melewati batas")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, alamat, nil)
	if err != nil {
		return err
	}
	resp, err := klien.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %s", resp.Status)
	}
	if resp.ContentLength > batasPaket {
		return fmt.Errorf("paket terlalu besar")
	}
	tmp, err := os.CreateTemp("", "unicorn-paket-*.zip")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, h), io.LimitReader(resp.Body, batasPaket+1))
	if err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if n != p.Ukuran {
		return fmt.Errorf("ukuran tidak cocok: katalog=%d unduhan=%d", p.Ukuran, n)
	}
	if hex.EncodeToString(h.Sum(nil)) != p.SHA256 {
		return fmt.Errorf("SHA-256 tidak cocok")
	}
	if !strings.EqualFold(filepath.Ext(p.URL), ".zip") {
		return fmt.Errorf("format paket belum didukung (wajib .zip)")
	}
	tujuan := filepath.Join(akar, p.Kategori, p.ID)
	if err := os.MkdirAll(akar, 0755); err != nil {
		return err
	}
	sementara, err := os.MkdirTemp(akar, ".pasang-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(sementara)
	if err := ekstrakZIP(tmp.Name(), sementara); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(tujuan), 0755); err != nil {
		return err
	}
	cadangan := tujuan + ".lama"
	_ = os.RemoveAll(cadangan)
	if _, err := os.Stat(tujuan); err == nil {
		if err := os.Rename(tujuan, cadangan); err != nil {
			return err
		}
	}
	if err := os.Rename(sementara, tujuan); err != nil {
		_ = os.Rename(cadangan, tujuan)
		return err
	}
	_ = os.RemoveAll(cadangan)
	return nil
}

func ekstrakZIP(arsip, tujuan string) error {
	zr, err := zip.OpenReader(arsip)
	if err != nil {
		return fmt.Errorf("ZIP tidak valid: %w", err)
	}
	defer zr.Close()
	if len(zr.File) == 0 {
		return fmt.Errorf("ZIP kosong")
	}
	var total int64
	for _, f := range zr.File {
		nama := f.Name
		if strings.Contains(nama, "\\") || strings.HasPrefix(nama, "/") || path.IsAbs(nama) {
			return fmt.Errorf("jalur ZIP tidak aman: %q", nama)
		}
		bersih := path.Clean(nama)
		if bersih == "." || bersih == ".." || strings.HasPrefix(bersih, "../") {
			return fmt.Errorf("jalur ZIP keluar dari direktori: %q", nama)
		}
		mode := f.Mode()
		if mode&os.ModeSymlink != 0 || (mode&os.ModeType != 0 && !mode.IsRegular() && !mode.IsDir()) {
			return fmt.Errorf("tipe entri ZIP dilarang: %q", nama)
		}
		lokasi := filepath.Join(tujuan, filepath.FromSlash(bersih))
		rel, err := filepath.Rel(tujuan, lokasi)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
			return fmt.Errorf("jalur ZIP tidak aman: %q", nama)
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(lokasi, 0755); err != nil {
				return err
			}
			continue
		}
		total += int64(f.UncompressedSize64)
		if total > 2<<30 {
			return fmt.Errorf("ukuran hasil ekstraksi melewati batas")
		}
		if err := os.MkdirAll(filepath.Dir(lokasi), 0755); err != nil {
			return err
		}
		r, err := f.Open()
		if err != nil {
			return err
		}
		izin := mode.Perm()
		if izin == 0 {
			izin = 0644
		}
		out, err := os.OpenFile(lokasi, os.O_CREATE|os.O_EXCL|os.O_WRONLY, izin)
		if err != nil {
			r.Close()
			return err
		}
		_, cpErr := io.Copy(out, io.LimitReader(r, int64(f.UncompressedSize64)+1))
		closeErr := out.Close()
		readCloseErr := r.Close()
		if cpErr != nil {
			return cpErr
		}
		if closeErr != nil {
			return closeErr
		}
		if readCloseErr != nil {
			return readCloseErr
		}
		if err := os.Chmod(lokasi, izin); err != nil {
			return err
		}
		if st, err := os.Stat(lokasi); err != nil || uint64(st.Size()) != f.UncompressedSize64 {
			return fmt.Errorf("ukuran entri ZIP tidak cocok: %q", nama)
		}
	}
	return nil
}
