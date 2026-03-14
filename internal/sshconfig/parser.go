package sshconfig

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/grzegorzholak/sshpick/internal/filter"
	"github.com/grzegorzholak/sshpick/internal/model"
)

type Parser struct{}

func NewParser() Parser {
	return Parser{}
}

func (p Parser) ParseFile(path string) ([]model.Host, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open ssh config %q: %w", path, err)
	}
	defer file.Close()

	hosts, err := p.Parse(file, path)
	if err != nil {
		return nil, fmt.Errorf("parse ssh config %q: %w", path, err)
	}

	return hosts, nil
}

func (p Parser) Parse(reader io.Reader, sourcePath string) ([]model.Host, error) {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	var (
		lineNumber int
		current    *section
		hosts      []model.Host
	)

	flush := func() {
		if current == nil {
			return
		}

		for _, alias := range current.aliases {
			if filter.HasPattern(alias) {
				continue
			}

			hosts = append(hosts, model.Host{
				Alias:        alias,
				HostName:     current.hostName,
				User:         current.user,
				Port:         current.port,
				IdentityFile: current.identityFile,
				ProxyJump:    current.proxyJump,
				SourcePath:   sourcePath,
			})
		}
	}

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

		switch strings.ToLower(key) {
		case "host":
			flush()
			current = &section{aliases: strings.Fields(value)}
		case "hostname":
			if current != nil {
				current.hostName = value
			}
		case "user":
			if current != nil {
				current.user = value
			}
		case "port":
			if current != nil {
				current.port = value
			}
		case "identityfile":
			if current != nil {
				current.identityFile = value
			}
		case "proxyjump":
			if current != nil {
				current.proxyJump = value
			}
		default:
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan line %s: %w", strconv.Itoa(lineNumber), err)
	}

	flush()

	return hosts, nil
}

type section struct {
	aliases      []string
	hostName     string
	user         string
	port         string
	identityFile string
	proxyJump    string
}

func splitDirective(line string) (string, string, bool) {
	index := strings.IndexFunc(line, func(r rune) bool {
		return r == ' ' || r == '\t'
	})
	if index == -1 {
		return "", "", false
	}

	key := strings.TrimSpace(line[:index])
	value := strings.TrimSpace(line[index+1:])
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
