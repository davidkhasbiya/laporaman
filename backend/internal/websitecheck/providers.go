package websitecheck

import (
	"context"
	"os"
	"strings"
)

type UnavailableProvider struct {
	name   string
	keyEnv string
}

func NewUnavailableProvider(name, keyEnv string) UnavailableProvider {
	return UnavailableProvider{name: name, keyEnv: keyEnv}
}

func (provider UnavailableProvider) Check(_ context.Context, _ string) SourceResult {
	message := "Integrasi sumber ini belum tersedia; tidak ada request yang dikirim."
	if strings.TrimSpace(os.Getenv(provider.keyEnv)) == "" {
		message = "API key belum dikonfigurasi; tidak ada request yang dikirim."
	}

	return SourceResult{
		Name:    provider.name,
		Kind:    "external",
		Status:  SourceUnavailable,
		Summary: message,
	}
}
