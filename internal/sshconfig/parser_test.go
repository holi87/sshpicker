package sshconfig

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/holi87/sshpicker/internal/model"
)

func TestParseFileSingleHost(t *testing.T) {
	t.Parallel()

	hosts := parseFixture(t, "single-host.conf")
	if len(hosts) != 1 {
		t.Fatalf("len(hosts) = %d, want 1", len(hosts))
	}

	host := hosts[0]
	if host.Alias != "prod" {
		t.Fatalf("Alias = %q, want prod", host.Alias)
	}
	if host.HostName != "prod.example.com" {
		t.Fatalf("HostName = %q, want prod.example.com", host.HostName)
	}
	if host.User != "deploy" {
		t.Fatalf("User = %q, want deploy", host.User)
	}
	if host.Port != "2222" {
		t.Fatalf("Port = %q, want 2222", host.Port)
	}
	if host.IdentityFile != "~/.ssh/id_prod" {
		t.Fatalf("IdentityFile = %q, want ~/.ssh/id_prod", host.IdentityFile)
	}
	if host.ProxyJump != "bastion" {
		t.Fatalf("ProxyJump = %q, want bastion", host.ProxyJump)
	}
	if filepath.Base(host.SourcePath) != "single-host.conf" {
		t.Fatalf("SourcePath = %q, want fixture path", host.SourcePath)
	}
}

func TestParseFileMultipleHosts(t *testing.T) {
	t.Parallel()

	hosts := parseFixture(t, "multiple-hosts.conf")
	if len(hosts) != 2 {
		t.Fatalf("len(hosts) = %d, want 2", len(hosts))
	}

	if hosts[0].Alias != "app" || hosts[1].Alias != "db" {
		t.Fatalf("aliases = [%s %s], want [app db]", hosts[0].Alias, hosts[1].Alias)
	}
}

func TestParseFileMultipleAliasesInOneHostLine(t *testing.T) {
	t.Parallel()

	hosts := parseFixture(t, "multiple-aliases.conf")
	if len(hosts) != 2 {
		t.Fatalf("len(hosts) = %d, want 2", len(hosts))
	}

	if hosts[0].Alias != "stage-a" || hosts[1].Alias != "stage-b" {
		t.Fatalf("aliases = [%s %s], want [stage-a stage-b]", hosts[0].Alias, hosts[1].Alias)
	}
	if hosts[0].HostName != hosts[1].HostName {
		t.Fatalf("expected shared HostName, got %q and %q", hosts[0].HostName, hosts[1].HostName)
	}
}

func TestParseFileIgnoresCommentsAndBlankLines(t *testing.T) {
	t.Parallel()

	hosts := parseFixture(t, "comments-and-blanks.conf")
	if len(hosts) != 1 {
		t.Fatalf("len(hosts) = %d, want 1", len(hosts))
	}

	if hosts[0].Alias != "qa" {
		t.Fatalf("Alias = %q, want qa", hosts[0].Alias)
	}
}

func TestParseFileIgnoresWildcardOnlyEntries(t *testing.T) {
	t.Parallel()

	hosts := parseFixture(t, "wildcard.conf")
	if len(hosts) != 1 {
		t.Fatalf("len(hosts) = %d, want 1", len(hosts))
	}

	if hosts[0].Alias != "prod" {
		t.Fatalf("Alias = %q, want prod", hosts[0].Alias)
	}
}

func TestParseFileHandlesMissingOptionalFields(t *testing.T) {
	t.Parallel()

	hosts := parseFixture(t, "missing-optionals.conf")
	if len(hosts) != 1 {
		t.Fatalf("len(hosts) = %d, want 1", len(hosts))
	}

	host := hosts[0]
	if host.Alias != "minimal" {
		t.Fatalf("Alias = %q, want minimal", host.Alias)
	}
	if host.HostName != "minimal.example.com" {
		t.Fatalf("HostName = %q, want minimal.example.com", host.HostName)
	}
	if host.User != "" || host.Port != "" || host.IdentityFile != "" || host.ProxyJump != "" {
		t.Fatalf("expected empty optional fields, got %#v", host)
	}
}

func TestParseFileResolvesRelativeIncludePaths(t *testing.T) {
	t.Parallel()

	parser := NewParser()
	path := filepath.Join("..", "..", "testdata", "sshconfig", "include-relative", "config")
	hosts, err := parser.ParseFile(path)
	if err != nil {
		t.Fatalf("ParseFile(%q) error = %v", path, err)
	}

	if len(hosts) != 2 {
		t.Fatalf("len(hosts) = %d, want 2", len(hosts))
	}
	if hosts[0].Alias != "bastion" || hosts[1].Alias != "app" {
		t.Fatalf("aliases = [%s %s], want [bastion app]", hosts[0].Alias, hosts[1].Alias)
	}
	if filepath.Base(hosts[0].SourcePath) != "shared.conf" {
		t.Fatalf("SourcePath = %q, want included file path", hosts[0].SourcePath)
	}
}

func TestParseFileResolvesAbsoluteIncludePaths(t *testing.T) {
	t.Parallel()

	tempDir := t.TempDir()
	includePath := filepath.Join(tempDir, "included.conf")
	configPath := filepath.Join(tempDir, "config")

	if err := os.WriteFile(includePath, []byte("Host abs\n    HostName absolute.example.com\n"), 0o644); err != nil {
		t.Fatalf("WriteFile(include) error = %v", err)
	}
	configContents := "Include " + includePath + "\n"
	if err := os.WriteFile(configPath, []byte(configContents), 0o644); err != nil {
		t.Fatalf("WriteFile(config) error = %v", err)
	}

	parser := NewParser()
	hosts, err := parser.ParseFile(configPath)
	if err != nil {
		t.Fatalf("ParseFile(%q) error = %v", configPath, err)
	}

	if len(hosts) != 1 || hosts[0].Alias != "abs" {
		t.Fatalf("hosts = %#v, want alias abs", hosts)
	}
}

func TestParseFileDeduplicatesAliasesFromIncludedFiles(t *testing.T) {
	t.Parallel()

	parser := NewParser()
	path := filepath.Join("..", "..", "testdata", "sshconfig", "duplicate-alias.conf")
	hosts, err := parser.ParseFile(path)
	if err != nil {
		t.Fatalf("ParseFile(%q) error = %v", path, err)
	}

	if len(hosts) != 1 {
		t.Fatalf("len(hosts) = %d, want 1", len(hosts))
	}
	if hosts[0].HostName != "from-include.example.com" {
		t.Fatalf("HostName = %q, want from-include.example.com", hosts[0].HostName)
	}
}

func TestParseFileReturnsErrorForMissingIncludedFile(t *testing.T) {
	t.Parallel()

	parser := NewParser()
	path := filepath.Join("..", "..", "testdata", "sshconfig", "missing-include.conf")
	if _, err := parser.ParseFile(path); err == nil {
		t.Fatal("ParseFile() error = nil, want missing include error")
	}
}

func parseFixture(t *testing.T, name string) []model.Host {
	t.Helper()

	parser := NewParser()
	path := filepath.Join("..", "..", "testdata", "sshconfig", name)
	hosts, err := parser.ParseFile(path)
	if err != nil {
		t.Fatalf("ParseFile(%q) error = %v", path, err)
	}

	return hosts
}
