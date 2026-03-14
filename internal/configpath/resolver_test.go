package configpath

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestResolveUsesDefaultSSHConfigPath(t *testing.T) {
	t.Parallel()

	resolver := NewWithHomeDir(func() (string, error) {
		return "/Users/tester", nil
	})

	path, err := resolver.Resolve("")
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}

	want := filepath.Join("/Users/tester", ".ssh", "config")
	if path != want {
		t.Fatalf("Resolve() path = %q, want %q", path, want)
	}
}

func TestResolveExpandsTildeOverride(t *testing.T) {
	t.Parallel()

	resolver := NewWithHomeDir(func() (string, error) {
		return "/Users/tester", nil
	})

	path, err := resolver.Resolve("~/configs/ssh.conf")
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}

	want := filepath.Join("/Users/tester", "configs", "ssh.conf")
	if path != want {
		t.Fatalf("Resolve() path = %q, want %q", path, want)
	}
}

func TestResolveReturnsOverrideWhenProvided(t *testing.T) {
	t.Parallel()

	resolver := NewWithHomeDir(func() (string, error) {
		t.Fatal("home dir resolver should not be called")
		return "", nil
	})

	path, err := resolver.Resolve("/tmp/custom.conf")
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}

	if path != "/tmp/custom.conf" {
		t.Fatalf("Resolve() path = %q, want /tmp/custom.conf", path)
	}
}

func TestResolveReturnsHomeDirError(t *testing.T) {
	t.Parallel()

	resolver := NewWithHomeDir(func() (string, error) {
		return "", errors.New("boom")
	})

	if _, err := resolver.Resolve(""); err == nil {
		t.Fatal("Resolve() error = nil, want error")
	}
}
