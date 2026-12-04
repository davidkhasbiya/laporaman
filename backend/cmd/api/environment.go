package main

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

func loadBackendEnv() error {
	currentDir, err := os.Getwd()
	if err != nil {
		return errors.New("cannot locate the backend environment file")
	}
	return loadBackendEnvFrom(currentDir)
}

func loadBackendEnvFrom(startDir string) error {
	dir, err := filepath.Abs(startDir)
	if err != nil {
		return errors.New("cannot locate the backend environment file")
	}

	for {
		envPath := filepath.Join(dir, "backend", ".env")
		if filepath.Base(dir) == "backend" {
			envPath = filepath.Join(dir, ".env")
		}

		info, statErr := os.Stat(envPath)
		switch {
		case statErr == nil:
			if info.IsDir() {
				return errors.New("backend environment path is not a file")
			}
			if err := godotenv.Load(envPath); err != nil {
				return errors.New("backend .env could not be parsed")
			}
			return nil
		case !errors.Is(statErr, os.ErrNotExist):
			return errors.New("backend .env could not be read")
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return nil
		}
		dir = parent
	}
}
