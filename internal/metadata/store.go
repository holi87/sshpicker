package metadata

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const maxRecents = 20

type State struct {
	Favorites []string `json:"favorites"`
	Recents   []string `json:"recents"`
}

type Store struct {
	configDir func() (string, error)
}

func NewStore() Store {
	return Store{configDir: os.UserConfigDir}
}

func NewStoreWithConfigDir(configDir func() (string, error)) Store {
	return Store{configDir: configDir}
}

func (s Store) Path() (string, error) {
	baseDir, err := s.configDir()
	if err != nil {
		return "", fmt.Errorf("resolve user config directory: %w", err)
	}

	return filepath.Join(baseDir, "sshpick", "metadata.json"), nil
}

func (s Store) Load() (State, error) {
	path, err := s.Path()
	if err != nil {
		return State{}, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return State{}, nil
		}

		return State{}, fmt.Errorf("read metadata file %q: %w", path, err)
	}

	var state State
	if err := json.Unmarshal(data, &state); err != nil {
		return State{}, fmt.Errorf("decode metadata file %q: %w", path, err)
	}

	return normalize(state), nil
}

func (s Store) Save(state State) error {
	path, err := s.Path()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create metadata directory: %w", err)
	}

	state = normalize(state)
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("encode metadata: %w", err)
	}
	data = append(data, '\n')

	tempFile, err := os.CreateTemp(filepath.Dir(path), "metadata-*.json")
	if err != nil {
		return fmt.Errorf("create temp metadata file: %w", err)
	}

	tempPath := tempFile.Name()
	if _, err := tempFile.Write(data); err != nil {
		tempFile.Close()
		_ = os.Remove(tempPath)
		return fmt.Errorf("write temp metadata file: %w", err)
	}
	if err := tempFile.Close(); err != nil {
		_ = os.Remove(tempPath)
		return fmt.Errorf("close temp metadata file: %w", err)
	}

	if err := os.Rename(tempPath, path); err != nil {
		_ = os.Remove(tempPath)
		return fmt.Errorf("replace metadata file: %w", err)
	}

	return nil
}

func (s Store) AddFavorite(alias string) error {
	state, err := s.Load()
	if err != nil {
		return err
	}

	state.Favorites = append(state.Favorites, alias)
	return s.Save(state)
}

func (s Store) RemoveFavorite(alias string) error {
	state, err := s.Load()
	if err != nil {
		return err
	}

	filtered := make([]string, 0, len(state.Favorites))
	for _, item := range state.Favorites {
		if item == alias {
			continue
		}
		filtered = append(filtered, item)
	}

	state.Favorites = filtered
	return s.Save(state)
}

func (s Store) RecordRecent(alias string) error {
	state, err := s.Load()
	if err != nil {
		return err
	}

	recents := []string{alias}
	for _, item := range state.Recents {
		if item == alias {
			continue
		}
		recents = append(recents, item)
		if len(recents) == maxRecents {
			break
		}
	}

	state.Recents = recents
	return s.Save(state)
}

func (s Store) Favorites() ([]string, error) {
	state, err := s.Load()
	if err != nil {
		return nil, err
	}

	return append([]string(nil), state.Favorites...), nil
}

func (s Store) Recents() ([]string, error) {
	state, err := s.Load()
	if err != nil {
		return nil, err
	}

	return append([]string(nil), state.Recents...), nil
}

func normalize(state State) State {
	state.Favorites = unique(state.Favorites)
	state.Recents = unique(state.Recents)
	if len(state.Recents) > maxRecents {
		state.Recents = state.Recents[:maxRecents]
	}

	return state
}

func unique(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))

	for _, value := range values {
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}

		seen[value] = struct{}{}
		result = append(result, value)
	}

	return result
}
