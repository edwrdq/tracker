package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"
)

type Package struct {
	Name       string    `json:"name"`
	Number     string    `json:"number"`
	AddedAt    time.Time `json:"addedAt"`
	LastStatus string    `json:"lastStatus,omitempty"`
	UpdatedAt  time.Time `json:"updatedAt,omitempty"`
}

type Store struct {
	path     string
	Packages []Package `json:"packages"`
}

func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("store: finding config dir: %w", err)
	}
	return filepath.Join(dir, "track", "packages.json"), nil
}

func Load() (*Store, error) {
	path, err := Path()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return &Store{path: path}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store: reading %s: %w", path, err)
	}

	var s Store
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("store: parsing %s: %w", path, err)
	}
	s.path = path
	return &s, nil
}

func (s *Store) Save() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf("store: creating dir: %w", err)
	}

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("store: encoding: %w", err)
	}

	if err := os.WriteFile(s.path, data, 0o644); err != nil {
		return fmt.Errorf("store: writing %s: %w", s.path, err)
	}
	return nil
}

func (s *Store) Add(p Package) error {
	for _, existing := range s.Packages {
		if existing.Name == p.Name {
			return fmt.Errorf("store: a package named %q already exists", p.Name)
		}
		if existing.Number == p.Number {
			return fmt.Errorf("store: %s is already saved as %q", p.Number, existing.Name)
		}
	}
	s.Packages = append(s.Packages, p)
	return nil
}

func (s *Store) Remove(nameOrNumber string) error {
	for i, p := range s.Packages {
		if p.Name == nameOrNumber || p.Number == nameOrNumber {
			s.Packages = slices.Delete(s.Packages, i, i+1)
			return nil
		}
	}
	return fmt.Errorf("store: no package named or numbered %q", nameOrNumber)
}
