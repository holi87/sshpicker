package metadata

import (
	"path/filepath"
	"testing"
)

func TestStoreAddAndRemoveFavorite(t *testing.T) {
	t.Parallel()

	store := newTempStore(t)
	if err := store.AddFavorite("prod"); err != nil {
		t.Fatalf("AddFavorite() error = %v", err)
	}
	if err := store.AddFavorite("prod"); err != nil {
		t.Fatalf("AddFavorite() duplicate error = %v", err)
	}
	if err := store.AddFavorite("db"); err != nil {
		t.Fatalf("AddFavorite() second error = %v", err)
	}

	favorites, err := store.Favorites()
	if err != nil {
		t.Fatalf("Favorites() error = %v", err)
	}
	if len(favorites) != 2 || favorites[0] != "prod" || favorites[1] != "db" {
		t.Fatalf("Favorites() = %#v, want [prod db]", favorites)
	}

	if err := store.RemoveFavorite("prod"); err != nil {
		t.Fatalf("RemoveFavorite() error = %v", err)
	}

	favorites, err = store.Favorites()
	if err != nil {
		t.Fatalf("Favorites() after remove error = %v", err)
	}
	if len(favorites) != 1 || favorites[0] != "db" {
		t.Fatalf("Favorites() after remove = %#v, want [db]", favorites)
	}
}

func TestStoreRecordsRecentsInMostRecentOrder(t *testing.T) {
	t.Parallel()

	store := newTempStore(t)
	if err := store.RecordRecent("app"); err != nil {
		t.Fatalf("RecordRecent(app) error = %v", err)
	}
	if err := store.RecordRecent("db"); err != nil {
		t.Fatalf("RecordRecent(db) error = %v", err)
	}
	if err := store.RecordRecent("app"); err != nil {
		t.Fatalf("RecordRecent(app second) error = %v", err)
	}

	recents, err := store.Recents()
	if err != nil {
		t.Fatalf("Recents() error = %v", err)
	}
	if len(recents) != 2 || recents[0] != "app" || recents[1] != "db" {
		t.Fatalf("Recents() = %#v, want [app db]", recents)
	}
}

func TestStoreReturnsEmptyStateWhenFileDoesNotExist(t *testing.T) {
	t.Parallel()

	store := newTempStore(t)
	state, err := store.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if len(state.Favorites) != 0 || len(state.Recents) != 0 {
		t.Fatalf("Load() = %#v, want empty state", state)
	}
}

func TestStorePathUsesUserConfigDir(t *testing.T) {
	t.Parallel()

	baseDir := t.TempDir()
	store := NewStoreWithConfigDir(func() (string, error) {
		return baseDir, nil
	})

	path, err := store.Path()
	if err != nil {
		t.Fatalf("Path() error = %v", err)
	}

	want := filepath.Join(baseDir, "sshpick", "metadata.json")
	if path != want {
		t.Fatalf("Path() = %q, want %q", path, want)
	}
}

func newTempStore(t *testing.T) Store {
	t.Helper()

	baseDir := t.TempDir()
	return NewStoreWithConfigDir(func() (string, error) {
		return baseDir, nil
	})
}
