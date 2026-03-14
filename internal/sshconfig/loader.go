package sshconfig

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type fileLoader struct {
	open    func(string) (io.ReadCloser, error)
	glob    func(string) ([]string, error)
	homeDir func() (string, error)
}

func newFileLoader() fileLoader {
	return fileLoader{
		open: func(name string) (io.ReadCloser, error) {
			return os.Open(name)
		},
		glob:    filepath.Glob,
		homeDir: os.UserHomeDir,
	}
}

func (l fileLoader) Load(path string) ([]directive, error) {
	return l.loadRecursive(filepath.Clean(path), map[string]bool{})
}

func (l fileLoader) loadRecursive(path string, stack map[string]bool) ([]directive, error) {
	if stack[path] {
		return nil, fmt.Errorf("include cycle detected for %q", path)
	}

	stack[path] = true
	defer delete(stack, path)

	reader, err := l.open(path)
	if err != nil {
		return nil, fmt.Errorf("open ssh config %q: %w", path, err)
	}
	defer reader.Close()

	directives, err := parseDirectives(reader, path)
	if err != nil {
		return nil, fmt.Errorf("parse ssh config %q: %w", path, err)
	}

	flattened := make([]directive, 0, len(directives))
	for _, entry := range directives {
		if !strings.EqualFold(entry.key, "Include") {
			flattened = append(flattened, entry)
			continue
		}

		includePaths, err := l.resolveIncludePaths(entry)
		if err != nil {
			return nil, err
		}

		for _, includePath := range includePaths {
			nested, err := l.loadRecursive(includePath, stack)
			if err != nil {
				return nil, err
			}
			flattened = append(flattened, nested...)
		}
	}

	return flattened, nil
}

func (l fileLoader) resolveIncludePaths(entry directive) ([]string, error) {
	patterns := strings.Fields(entry.value)
	paths := make([]string, 0, len(patterns))

	for _, pattern := range patterns {
		resolved, err := l.resolvePattern(filepath.Dir(entry.sourcePath), pattern)
		if err != nil {
			return nil, fmt.Errorf("resolve include %q from %q: %w", pattern, entry.sourcePath, err)
		}

		matches, err := l.glob(resolved)
		if err != nil {
			return nil, fmt.Errorf("expand include %q from %q: %w", pattern, entry.sourcePath, err)
		}

		if len(matches) == 0 {
			if hasGlobMeta(pattern) {
				continue
			}

			return nil, fmt.Errorf("include %q from %q not found", pattern, entry.sourcePath)
		}

		sort.Strings(matches)
		for _, match := range matches {
			paths = append(paths, filepath.Clean(match))
		}
	}

	return paths, nil
}

func (l fileLoader) resolvePattern(baseDir, pattern string) (string, error) {
	if pattern == "~" || strings.HasPrefix(pattern, "~/") {
		homeDir, err := l.homeDir()
		if err != nil {
			return "", err
		}

		return filepath.Join(homeDir, strings.TrimPrefix(pattern, "~/")), nil
	}

	if filepath.IsAbs(pattern) {
		return filepath.Clean(pattern), nil
	}

	return filepath.Clean(filepath.Join(baseDir, pattern)), nil
}

func hasGlobMeta(pattern string) bool {
	return strings.ContainsAny(pattern, "*?[")
}
