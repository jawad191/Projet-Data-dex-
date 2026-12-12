package store

import (
    "encoding/json"
    "errors"
    "os"
    "path/filepath"
    "sync"
)

type FavoriteStore struct {
    mu       sync.RWMutex
    filePath string
    ids      []string
}

func NewFavoriteStore(filePath string) (*FavoriteStore, error) {
    s := &FavoriteStore{filePath: filePath, ids: []string{}}
    if err := s.load(); err != nil {
        return nil, err
    }
    return s, nil
}

func (s *FavoriteStore) load() error {
    s.mu.Lock()
    defer s.mu.Unlock()

    data, err := os.ReadFile(s.filePath)
    if err != nil {
        if errors.Is(err, os.ErrNotExist) {
            return s.saveLocked()
        }
        return err
    }
    if len(data) == 0 {
        s.ids = []string{}
        return nil
    }
    return json.Unmarshal(data, &s.ids)
}

func (s *FavoriteStore) saveLocked() error {
    if err := os.MkdirAll(filepath.Dir(s.filePath), 0o755); err != nil {
        return err
    }
    b, err := json.MarshalIndent(s.ids, "", "  ")
    if err != nil {
        return err
    }
    return os.WriteFile(s.filePath, b, 0o644)
}

func (s *FavoriteStore) List() []string {
    s.mu.RLock()
    defer s.mu.RUnlock()
    out := make([]string, len(s.ids))
    copy(out, s.ids)
    return out
}

func (s *FavoriteStore) IsFavorite(id string) bool {
    s.mu.RLock()
    defer s.mu.RUnlock()
    for _, existing := range s.ids {
        if existing == id {
            return true
        }
    }
    return false
}

func (s *FavoriteStore) Add(id string) error {
    id = filepath.Base(id)
    if id == "" || id == "." {
        return errors.New("identifiant invalide")
    }
    s.mu.Lock()
    defer s.mu.Unlock()
    for _, existing := range s.ids {
        if existing == id {
            return nil
        }
    }
    s.ids = append(s.ids, id)
    return s.saveLocked()
}

func (s *FavoriteStore) Remove(id string) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    next := make([]string, 0, len(s.ids))
    for _, existing := range s.ids {
        if existing != id {
            next = append(next, existing)
        }
    }
    s.ids = next
    return s.saveLocked()
}
