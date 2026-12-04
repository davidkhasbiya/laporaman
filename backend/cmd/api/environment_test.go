package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadBackendEnvFromRepositoryRoot(t *testing.T) {
	root := t.TempDir()
	backendDir := filepath.Join(root, "backend")
	if err := os.Mkdir(backendDir, 0700); err != nil {
		t.Fatal(err)
	}
	envPath := filepath.Join(backendDir, ".env")
	if err := os.WriteFile(envPath, []byte("LAPORAMAN_ENV_LOADER_TEST=from-file\n"), 0600); err != nil {
		t.Fatal(err)
	}

	unsetEnv(t, "LAPORAMAN_ENV_LOADER_TEST")
	if err := loadBackendEnvFrom(root); err != nil {
		t.Fatalf("loadBackendEnvFrom returned an error: %v", err)
	}
	if got := os.Getenv("LAPORAMAN_ENV_LOADER_TEST"); got != "from-file" {
		t.Fatalf("environment value = %q, want from-file", got)
	}
}

func TestLoadBackendEnvFromBackendDirectory(t *testing.T) {
	root := t.TempDir()
	backendDir := filepath.Join(root, "backend")
	if err := os.Mkdir(backendDir, 0700); err != nil {
		t.Fatal(err)
	}
	envPath := filepath.Join(backendDir, ".env")
	if err := os.WriteFile(envPath, []byte("LAPORAMAN_ENV_LOADER_TEST=backend-working-directory\n"), 0600); err != nil {
		t.Fatal(err)
	}

	unsetEnv(t, "LAPORAMAN_ENV_LOADER_TEST")
	if err := loadBackendEnvFrom(backendDir); err != nil {
		t.Fatalf("loadBackendEnvFrom returned an error: %v", err)
	}
	if got := os.Getenv("LAPORAMAN_ENV_LOADER_TEST"); got != "backend-working-directory" {
		t.Fatalf("environment value = %q, want backend-working-directory", got)
	}
}

func TestLoadBackendEnvPreservesProcessEnvironment(t *testing.T) {
	root := t.TempDir()
	backendDir := filepath.Join(root, "backend")
	if err := os.Mkdir(backendDir, 0700); err != nil {
		t.Fatal(err)
	}
	envPath := filepath.Join(backendDir, ".env")
	if err := os.WriteFile(envPath, []byte("LAPORAMAN_ENV_LOADER_TEST=file-value\n"), 0600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("LAPORAMAN_ENV_LOADER_TEST", "process-value")
	if err := loadBackendEnvFrom(root); err != nil {
		t.Fatalf("loadBackendEnvFrom returned an error: %v", err)
	}
	if got := os.Getenv("LAPORAMAN_ENV_LOADER_TEST"); got != "process-value" {
		t.Fatalf("environment value = %q, want process-value", got)
	}
}

func TestLoadBackendEnvAllowsMissingFile(t *testing.T) {
	if err := loadBackendEnvFrom(t.TempDir()); err != nil {
		t.Fatalf("missing .env file returned an error: %v", err)
	}
}

func unsetEnv(t *testing.T, name string) {
	t.Helper()
	value, existed := os.LookupEnv(name)
	if err := os.Unsetenv(name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if existed {
			_ = os.Setenv(name, value)
		} else {
			_ = os.Unsetenv(name)
		}
	})
}
