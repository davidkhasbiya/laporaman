package websitecheck

import (
	"fmt"
	"net"
	"net/url"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/idna"
)

const MaxURLLength = 300

type Target struct {
	URL    string
	Domain string
}

func NormalizeTarget(raw string) (Target, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return Target{}, fmt.Errorf("masukkan alamat website yang ingin diperiksa")
	}
	if utf8.RuneCountInString(value) > MaxURLLength {
		return Target{}, fmt.Errorf("alamat website maksimal 300 karakter")
	}
	if strings.ContainsAny(value, " \t\r\n") {
		return Target{}, fmt.Errorf("alamat tidak boleh mengandung spasi")
	}
	if strings.Contains(value, `\`) {
		return Target{}, fmt.Errorf("format alamat website belum valid")
	}

	parsed, err := url.Parse(value)
	if err != nil {
		return Target{}, fmt.Errorf("format alamat website belum valid")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return Target{}, fmt.Errorf("gunakan alamat lengkap yang diawali http:// atau https://")
	}
	if parsed.Opaque != "" || parsed.Host == "" {
		return Target{}, fmt.Errorf("masukkan satu domain dengan protokol HTTP atau HTTPS")
	}
	if parsed.User != nil {
		return Target{}, fmt.Errorf("alamat website tidak boleh berisi nama pengguna atau kata sandi")
	}
	if strings.Contains(parsed.Host, ":") || parsed.Port() != "" {
		return Target{}, fmt.Errorf("alamat website tidak boleh menyertakan port")
	}

	host := strings.TrimSuffix(parsed.Hostname(), ".")
	if host == "" {
		return Target{}, fmt.Errorf("masukkan nama domain yang valid")
	}

	asciiHost, err := idna.Lookup.ToASCII(host)
	if err != nil {
		return Target{}, fmt.Errorf("nama domain belum valid")
	}
	asciiHost = strings.ToLower(asciiHost)
	if net.ParseIP(asciiHost) != nil {
		return Target{}, fmt.Errorf("masukkan nama domain, bukan alamat IP")
	}
	if asciiHost == "localhost" || strings.HasSuffix(asciiHost, ".localhost") {
		return Target{}, fmt.Errorf("alamat localhost tidak dapat diperiksa")
	}

	labels := strings.Split(asciiHost, ".")
	if len(labels) < 2 || len(asciiHost) > 253 {
		return Target{}, fmt.Errorf("masukkan nama domain publik yang valid")
	}
	for _, label := range labels {
		if len(label) == 0 || len(label) > 63 ||
			label[0] == '-' || label[len(label)-1] == '-' {
			return Target{}, fmt.Errorf("nama domain belum valid")
		}
		for _, char := range label {
			if (char < 'a' || char > 'z') &&
				(char < '0' || char > '9') &&
				char != '-' {
				return Target{}, fmt.Errorf("nama domain belum valid")
			}
		}
	}
	lastLabel := labels[len(labels)-1]
	if !strings.HasPrefix(lastLabel, "xn--") && !containsLetter(lastLabel) {
		return Target{}, fmt.Errorf("nama domain belum valid")
	}

	parsed.Scheme = scheme
	parsed.Host = asciiHost
	parsed.User = nil
	return Target{URL: parsed.String(), Domain: asciiHost}, nil
}

func containsLetter(value string) bool {
	for _, char := range value {
		if char >= 'a' && char <= 'z' {
			return true
		}
	}
	return false
}
