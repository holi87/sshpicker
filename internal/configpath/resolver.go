package configpath

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Resolver struct {
	homeDir func() (string, error)
}

func New() Resolver {
	return Resolver{homeDir: os.UserHomeDir}
}

func NewWithHomeDir(homeDir func() (string, error)) Resolver {
	return Resolver{homeDir: homeDir}
}

func (r Resolver) Resolve(override string) (string, error) {
	path := strings.TrimSpace(override)
	if path == "" {
		homeDir, err := r.homeDir()
		if err != nil {
			return "", fmt.Errorf("resolve home directory: %w", err)
		}

		return filepath.Join(homeDir, ".ssh", "config"), nil
	}

	if path == "~" || strings.HasPrefix(path, "~/") {
		homeDir, err := r.homeDir()
		if err != nil {
			return "", fmt.Errorf("resolve home directory: %w", err)
		}

		path = filepath.Join(homeDir, strings.TrimPrefix(path, "~/"))
	}

	return filepath.Clean(path), nil
}
