package catalog

import (
	"github.com/holi87/sshpicker/internal/metadata"
	"github.com/holi87/sshpicker/internal/model"
)

type hostParser interface {
	ParseFile(path string) ([]model.Host, error)
}

type metadataReader interface {
	Load() (metadata.State, error)
}

type Service struct {
	parser   hostParser
	metadata metadataReader
}

func NewService(parser hostParser, metadata metadataReader) Service {
	return Service{
		parser:   parser,
		metadata: metadata,
	}
}

func (s Service) List(configPath string) ([]model.Host, error) {
	hosts, err := s.parser.ParseFile(configPath)
	if err != nil {
		return nil, err
	}

	state, err := s.metadata.Load()
	if err != nil {
		return nil, err
	}

	return metadata.OrderHosts(hosts, state), nil
}

func (s Service) HasAlias(configPath, alias string) (bool, error) {
	hosts, err := s.parser.ParseFile(configPath)
	if err != nil {
		return false, err
	}

	for _, host := range hosts {
		if host.Alias == alias {
			return true, nil
		}
	}

	return false, nil
}
