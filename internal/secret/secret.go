// Package secret provides Forge's local secret storage: a per-project,
// gitignored JSON file. It's the local-development layer described in
// the README, not a replacement for an enterprise secrets manager.
package secret

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/Morizz00/forge-cli/internal/forgedir"
)

const fileName = "secrets.json"

type Store struct {
	Values map[string]string `json:"values"`
}

func path(root string) string { return filepath.Join(forgedir.Dir(root), fileName) }

// Load reads the secret store, returning an empty one if none exists yet.
func Load(root string) (*Store, error) {
	data, err := os.ReadFile(path(root))
	if os.IsNotExist(err) {
		return &Store{Values: map[string]string{}}, nil
	}
	if err != nil {
		return nil, err
	}
	var s Store
	if json.Unmarshal(data, &s) != nil || s.Values == nil {
		s.Values = map[string]string{}
	}
	return &s, nil
}

// Save writes the store with owner-only permissions.
func Save(root string, s *Store) error {
	if err := forgedir.Ensure(root); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path(root), data, 0o600)
}

func Set(root, key, value string) error {
	s, err := Load(root)
	if err != nil {
		return err
	}
	s.Values[key] = value
	return Save(root, s)
}

// Remove deletes key, reporting whether it was present.
func Remove(root, key string) (bool, error) {
	s, err := Load(root)
	if err != nil {
		return false, err
	}
	if _, ok := s.Values[key]; !ok {
		return false, nil
	}
	delete(s.Values, key)
	return true, Save(root, s)
}
