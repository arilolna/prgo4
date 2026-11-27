// Package store — сховище пристроїв. Реалізація в пам'яті потокобезпечна.
package store

import (
	"errors"
	"sort"
	"sync"

	"prgo4/internal/model"
)

var (
	ErrNotFound = errors.New("device not found")
	ErrExists   = errors.New("device already exists")
)

// Store — контракт сховища (дає змогу підмінити реалізацію, наприклад на БД).
type Store interface {
	List() []model.Device
	Get(id string) (model.Device, error)
	Create(d model.Device) error
	Replace(d model.Device) error
	Delete(id string) error
}

// Memory — сховище на основі map із захистом sync.RWMutex.
type Memory struct {
	mu    sync.RWMutex
	items map[string]model.Device
}

func NewMemory() *Memory {
	return &Memory{items: make(map[string]model.Device)}
}

// List повертає пристрої, відсортовані за назвою (порядок стабільний).
func (m *Memory) List() []model.Device {
	m.mu.RLock()
	defer m.mu.RUnlock()

	out := make([]model.Device, 0, len(m.items))
	for _, d := range m.items {
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func (m *Memory) Get(id string) (model.Device, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	d, ok := m.items[id]
	if !ok {
		return model.Device{}, ErrNotFound
	}
	return d, nil
}

func (m *Memory) Create(d model.Device) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.items[d.ID]; ok {
		return ErrExists
	}
	m.items[d.ID] = d
	return nil
}

// Replace повністю замінює існуючий запис (семантика PUT).
func (m *Memory) Replace(d model.Device) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.items[d.ID]; !ok {
		return ErrNotFound
	}
	m.items[d.ID] = d
	return nil
}

func (m *Memory) Delete(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.items[id]; !ok {
		return ErrNotFound
	}
	delete(m.items, id)
	return nil
}
