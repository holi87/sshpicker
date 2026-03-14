package sshconfig

import (
	"fmt"
	"io"

	"github.com/holi87/sshpicker/internal/model"
)

type Parser struct {
	loader fileLoader
}

func NewParser() Parser {
	return Parser{loader: newFileLoader()}
}

func (p Parser) ParseFile(path string) ([]model.Host, error) {
	directives, err := p.loader.Load(path)
	if err != nil {
		return nil, err
	}

	return mapDirectivesToHosts(directives), nil
}

func (p Parser) Parse(reader io.Reader, sourcePath string) ([]model.Host, error) {
	directives, err := parseDirectives(reader, sourcePath)
	if err != nil {
		return nil, fmt.Errorf("parse ssh config %q: %w", sourcePath, err)
	}

	return mapDirectivesToHosts(directives), nil
}
