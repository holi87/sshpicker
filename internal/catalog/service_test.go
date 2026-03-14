package catalog

import (
	"testing"

	"github.com/holi87/sshpicker/internal/metadata"
	"github.com/holi87/sshpicker/internal/model"
)

func TestServiceListOrdersHostsByMetadata(t *testing.T) {
	t.Parallel()

	service := NewService(
		stubParser{hosts: []model.Host{{Alias: "app"}, {Alias: "prod"}, {Alias: "db"}}},
		stubMetadata{state: metadata.State{Recents: []string{"db", "prod"}}},
	)

	hosts, err := service.List("/tmp/config")
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if hosts[0].Alias != "db" || hosts[1].Alias != "prod" || hosts[2].Alias != "app" {
		t.Fatalf("ordered aliases = [%s %s %s], want [db prod app]", hosts[0].Alias, hosts[1].Alias, hosts[2].Alias)
	}
}

func TestServiceHasAliasFindsConfiguredAlias(t *testing.T) {
	t.Parallel()

	service := NewService(
		stubParser{hosts: []model.Host{{Alias: "prod"}}},
		stubMetadata{},
	)

	ok, err := service.HasAlias("/tmp/config", "prod")
	if err != nil {
		t.Fatalf("HasAlias() error = %v", err)
	}
	if !ok {
		t.Fatal("HasAlias() = false, want true")
	}
}

type stubParser struct {
	hosts []model.Host
	err   error
}

func (s stubParser) ParseFile(string) ([]model.Host, error) {
	return s.hosts, s.err
}

type stubMetadata struct {
	state metadata.State
	err   error
}

func (s stubMetadata) Load() (metadata.State, error) {
	return s.state, s.err
}
