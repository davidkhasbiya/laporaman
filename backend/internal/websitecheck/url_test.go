package websitecheck

import (
	"strings"
	"testing"
)

func TestNormalizeTargetAcceptsValidDomainAndNormalizesHost(t *testing.T) {
	target, err := NormalizeTarget(" HTTPS://Example.COM./login ")
	if err != nil {
		t.Fatalf("NormalizeTarget returned an error: %v", err)
	}
	if target.Domain != "example.com" {
		t.Fatalf("domain = %q, want example.com", target.Domain)
	}
	if target.URL != "https://example.com/login" {
		t.Fatalf("url = %q, want https://example.com/login", target.URL)
	}
}

func TestNormalizeTargetConvertsInternationalDomainToASCII(t *testing.T) {
	target, err := NormalizeTarget("https://bücher.de")
	if err != nil {
		t.Fatalf("NormalizeTarget returned an error: %v", err)
	}
	if target.Domain != "xn--bcher-kva.de" {
		t.Fatalf("domain = %q, want xn--bcher-kva.de", target.Domain)
	}
}

func TestNormalizeTargetRejectsInvalidInputs(t *testing.T) {
	tests := []struct {
		name string
		url  string
	}{
		{name: "empty", url: ""},
		{name: "missing scheme", url: "example.com"},
		{name: "unsupported scheme", url: "ftp://example.com"},
		{name: "IP address", url: "http://127.0.0.1"},
		{name: "numeric hostname", url: "http://2130706433"},
		{name: "localhost", url: "http://localhost"},
		{name: "localhost subdomain", url: "https://private.localhost"},
		{name: "port", url: "https://example.com:443"},
		{name: "credentials", url: "https://user:pass@example.com"},
		{name: "space", url: "https://example .com"},
		{name: "backslash", url: `https://example.com\@other.com`},
		{name: "single label", url: "https://intranet"},
		{name: "invalid label", url: "https://-bad.example"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := NormalizeTarget(test.url); err == nil {
				t.Fatalf("NormalizeTarget(%q) unexpectedly succeeded", test.url)
			}
		})
	}
}

func TestNormalizeTargetRejectsOverLengthURL(t *testing.T) {
	value := "https://example.com/" + strings.Repeat("a", MaxURLLength)
	if _, err := NormalizeTarget(value); err == nil {
		t.Fatal("NormalizeTarget accepted a URL longer than the configured maximum")
	}
}
