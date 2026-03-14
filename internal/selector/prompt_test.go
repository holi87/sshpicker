package selector

import (
	"testing"

	"github.com/grzegorzholak/sshpick/internal/model"
)

func TestSubtitleUsesKnownMetadata(t *testing.T) {
	t.Parallel()

	host := model.Host{
		Alias:    "prod",
		HostName: "prod.example.com",
		User:     "deploy",
		Port:     "2222",
	}

	got := subtitle(host)
	want := "deploy@prod.example.com | port 2222"
	if got != want {
		t.Fatalf("subtitle() = %q, want %q", got, want)
	}
}

func TestMatchesFindsAliasAndMetadata(t *testing.T) {
	t.Parallel()

	host := model.Host{
		Alias:    "bastion",
		HostName: "bastion.example.com",
		User:     "ops",
		Port:     "22",
	}

	searchItem := item{Host: host}
	if !matches(searchItem, "bast") {
		t.Fatal("matches() should match alias")
	}
	if !matches(searchItem, "ops") {
		t.Fatal("matches() should match metadata")
	}
	if matches(searchItem, "qa") {
		t.Fatal("matches() should not match unrelated query")
	}
}
