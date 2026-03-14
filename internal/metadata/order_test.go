package metadata

import (
	"testing"

	"github.com/holi87/sshpicker/internal/model"
)

func TestOrderHostsPlacesFavoritesBeforeRecentsAndOthers(t *testing.T) {
	t.Parallel()

	hosts := []model.Host{
		{Alias: "db"},
		{Alias: "app"},
		{Alias: "prod"},
	}

	ordered := OrderHosts(hosts, State{
		Favorites: []string{"prod"},
		Recents:   []string{"db"},
	})

	if ordered[0].Alias != "prod" || ordered[1].Alias != "db" || ordered[2].Alias != "app" {
		t.Fatalf("ordered aliases = [%s %s %s], want [prod db app]", ordered[0].Alias, ordered[1].Alias, ordered[2].Alias)
	}
}

func TestOrderHostsPlacesRecentsFirstWhenNoFavoritesExist(t *testing.T) {
	t.Parallel()

	hosts := []model.Host{
		{Alias: "prod"},
		{Alias: "app"},
		{Alias: "db"},
	}

	ordered := OrderHosts(hosts, State{
		Recents: []string{"db", "app"},
	})

	if ordered[0].Alias != "db" || ordered[1].Alias != "app" || ordered[2].Alias != "prod" {
		t.Fatalf("ordered aliases = [%s %s %s], want [db app prod]", ordered[0].Alias, ordered[1].Alias, ordered[2].Alias)
	}
}
