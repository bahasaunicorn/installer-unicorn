package main

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
)

type Perangkat struct {
	OS         string
	Arsitektur string
	Target     string
	Termux     bool
}

type Wilayah struct {
	Negara string
	Benua  string
	Locale string
}

func deteksiPerangkat() Perangkat {
	p := Perangkat{OS: runtime.GOOS, Arsitektur: runtime.GOARCH}
	termux := strings.Contains(strings.ToLower(os.Getenv("PREFIX")), "com.termux") || strings.Contains(strings.ToLower(os.Getenv("PREFIX")), "/termux")
	p.Termux = termux
	p.Target = targetDari(runtime.GOOS, runtime.GOARCH, termux)
	return p
}

func targetDari(goos, goarch string, termux bool) string {
	if goos == "android" && goarch == "arm64" {
		if termux {
			return "android-termux-aarch64"
		}
		return "android-native-aarch64"
	}
	if goos == "linux" && goarch == "amd64" {
		return "linux-x86_64"
	}
	if goos == "linux" && goarch == "arm64" {
		return "linux-aarch64"
	}
	return ""
}

func deteksiWilayah() Wilayah {
	w := Wilayah{}
	w.Negara = strings.ToUpper(strings.TrimSpace(os.Getenv("UNIV_NEGARA")))
	var cadangan string
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		v := strings.TrimSpace(os.Getenv(k))
		if v == "" {
			continue
		}
		if cadangan == "" {
			cadangan = v
		}
		if bahasaDariLocale(v) != "" || negaraDariLocale(v) != "" {
			w.Locale = v
			break
		}
	}
	if w.Locale == "" {
		w.Locale = cadangan
	}
	if runtime.GOOS == "android" && (w.Negara == "" || (bahasaDariLocale(w.Locale) == "" && negaraDariLocale(w.Locale) == "")) {
		if b, err := exec.Command("getprop", "persist.sys.locale").Output(); err == nil {
			if v := strings.TrimSpace(string(b)); v != "" {
				w.Locale = v
			}
		}
	}
	if w.Negara == "" {
		w.Negara = negaraDariLocale(w.Locale)
	}
	if w.Negara == "" {
		w.Negara = negaraDariZona(os.Getenv("TZ"))
	}
	w.Benua = benuaDariNegara(w.Negara)
	return w
}

func negaraDariLocale(locale string) string {
	v := strings.TrimSpace(strings.SplitN(locale, ".", 2)[0])
	v = strings.ReplaceAll(v, "-", "_")
	bagian := strings.Split(v, "_")
	if len(bagian) >= 2 && len(bagian[1]) == 2 {
		return strings.ToUpper(bagian[1])
	}
	return ""
}

func negaraDariZona(zona string) string {
	z := strings.TrimSpace(zona)
	if z == "" {
		return ""
	}
	peta := map[string]string{
		"Asia/Jakarta": "ID", "Asia/Pontianak": "ID", "Asia/Makassar": "ID", "Asia/Jayapura": "ID",
		"Asia/Bangkok": "TH", "Asia/Shanghai": "CN", "Asia/Hong_Kong": "HK", "Asia/Tokyo": "JP",
		"Asia/Seoul": "KR", "Asia/Kolkata": "IN", "Asia/Dubai": "AE", "Asia/Riyadh": "SA",
		"Europe/Paris": "FR", "Europe/Berlin": "DE", "Europe/Madrid": "ES", "Europe/London": "GB",
		"Europe/Moscow": "RU", "America/Sao_Paulo": "BR", "America/New_York": "US", "America/Los_Angeles": "US",
	}
	return peta[z]
}

func bahasaDariLocale(locale string) string {
	v := strings.ToLower(strings.SplitN(strings.TrimSpace(locale), "_", 2)[0])
	v = strings.SplitN(v, "-", 2)[0]
	peta := map[string]string{"id": "Indonesia", "en": "Inggris", "th": "Thailand", "zh": "Mandarin", "es": "Spanyol", "ar": "Arab", "fr": "Prancis", "ja": "Jepang", "ko": "Korea", "pt": "Portugis", "de": "Jerman", "ru": "Rusia"}
	return peta[v]
}

func bahasaDariNegara(negara string) string {
	peta := map[string]string{"ID": "Indonesia", "TH": "Thailand", "CN": "Mandarin", "ES": "Spanyol", "SA": "Arab", "FR": "Prancis", "JP": "Jepang", "KR": "Korea", "PT": "Portugis", "DE": "Jerman", "RU": "Rusia", "US": "Inggris", "GB": "Inggris", "CA": "Inggris", "AU": "Inggris", "NZ": "Inggris", "IE": "Inggris", "SG": "Inggris", "IN": "Inggris"}
	return peta[strings.ToUpper(negara)]
}

func benuaDariNegara(negara string) string {
	peta := map[string]string{
		"ID": "Asia", "TH": "Asia", "CN": "Asia", "HK": "Asia", "JP": "Asia", "KR": "Asia", "IN": "Asia", "AE": "Asia", "SA": "Asia",
		"FR": "Eropa", "DE": "Eropa", "ES": "Eropa", "GB": "Eropa", "RU": "Eropa", "PT": "Eropa",
		"BR": "Amerika Selatan", "US": "Amerika Utara", "CA": "Amerika Utara", "AU": "Oseania",
	}
	return peta[strings.ToUpper(negara)]
}

func bahasaLabel(b string) string {
	if b == "" {
		return "otomatis"
	}
	return b
}
