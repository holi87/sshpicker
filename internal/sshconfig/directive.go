package sshconfig

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

type directive struct {
	key        string
	value      string
	sourcePath string
	lineNumber int
}

func parseDirectives(reader io.Reader, sourcePath string) ([]directive, error) {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	directives := make([]directive, 0, 32)
	lineNumber := 0

	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(stripInlineComment(scanner.Text()))
		if line == "" {
			continue
		}

		key, value, ok := splitDirective(line)
		if !ok {
			continue
		}

		directives = append(directives, directive{
			key:        key,
			value:      value,
			sourcePath: sourcePath,
			lineNumber: lineNumber,
		})
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan line %d: %w", lineNumber, err)
	}

	return directives, nil
}

func splitDirective(line string) (string, string, bool) {
	line = strings.TrimSpace(line)
	if line == "" {
		return "", "", false
	}

	index := strings.IndexFunc(line, func(r rune) bool {
		return r == ' ' || r == '\t' || r == '='
	})
	if index == -1 {
		return "", "", false
	}

	key := strings.TrimSpace(line[:index])
	value := strings.TrimSpace(line[index:])
	value = strings.TrimLeft(value, " \t")
	if strings.HasPrefix(value, "=") {
		value = strings.TrimSpace(value[1:])
	}

	if key == "" || value == "" {
		return "", "", false
	}

	return key, value, true
}

func stripInlineComment(line string) string {
	var builder strings.Builder
	var quoted rune

	for i, r := range line {
		if quoted == 0 && (r == '"' || r == '\'') {
			quoted = r
			builder.WriteRune(r)
			continue
		}

		if quoted != 0 && r == quoted {
			quoted = 0
			builder.WriteRune(r)
			continue
		}

		if quoted == 0 && r == '#' {
			if i == 0 || line[i-1] == ' ' || line[i-1] == '\t' {
				break
			}
		}

		builder.WriteRune(r)
	}

	return builder.String()
}
