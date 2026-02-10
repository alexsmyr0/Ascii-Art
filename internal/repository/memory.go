package repository

import (
	"ascii-art/internal/data/model"
	"errors"
	"sync"
)

// Storage defines the interface for storage implementations.
type Storage interface {
	SetEntry(entry model.Entry) error
	GetEntry(key string) (*model.Entry, error)
	DeleteEntry(key string) error
}

// MemoryStorage is a thread-safe in‑memory storage.
type MemoryStorage struct {
	data map[string]model.Entry
	mu   sync.RWMutex
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		data: make(map[string]model.Entry),
	}
}

func (m *MemoryStorage) SetEntry(entry model.Entry) error {
	if entry.Key == "" {
		return errors.New("key cannot be empty")
	}
	if err := model.ValidateEntry(entry); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[entry.Key] = entry
	return nil
}

func (m *MemoryStorage) GetEntry(key string) (*model.Entry, error) {
	if key == "" {
		return nil, errors.New("key cannot be empty")
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	entry, exists := m.data[key]
	if !exists {
		return nil, errors.New("entry not found")
	}
	return &entry, nil
}

func (m *MemoryStorage) DeleteEntry(key string) error {
	if key == "" {
		return errors.New("key cannot be empty")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.data[key]; !exists {
		return errors.New("entry not found")
	}
	delete(m.data, key)
	return nil
}
