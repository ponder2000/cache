package keyvalue

import (
	"errors"
	"sync"
	"time"

	"github.com/ponder2000/cache/v2/pkg/core"
)

type mapCache struct {
	sync.RWMutex

	expirationDuration time.Duration
	items              map[string]*core.Item
}

func NewMapCache(expirationDuration time.Duration) *mapCache {
	return &mapCache{items: map[string]*core.Item{}, expirationDuration: expirationDuration}
}

func (m *mapCache) Purge() int {
	m.Lock()
	defer m.Unlock()

	now := time.Now()
	count := 0
	for k, item := range m.items {
		if item.IsExpired(now) {
			delete(m.items, k)
			count++
		}
	}
	return count
}

func (m *mapCache) Size() int {
	m.RLock()
	defer m.RUnlock()

	now := time.Now()
	count := 0
	for _, item := range m.items {
		if !item.IsExpired(now) {
			count++
		}
	}
	return count
}

func (m *mapCache) SizeAll() int {
	m.RLock()
	defer m.RUnlock()

	return len(m.items)
}

// Add adds the key and value pair if no unexpired item exists, else returns an error.
// Uses a single write lock for atomic check-and-set to avoid TOCTOU races.
func (m *mapCache) Add(key string, data any) error {
	item, e := core.NewItemPtr(data, m.expirationDuration)
	if e != nil {
		return e
	}

	m.Lock()
	defer m.Unlock()

	existing, ok := m.items[key]
	if ok && !existing.IsExpired(time.Now()) {
		return errors.New("cache already has the key")
	}
	m.items[key] = item
	return nil
}

// Set adds the key and value pair if not exist and overwrites if exists
func (m *mapCache) Set(key string, data any) error {
	item, e := core.NewItemPtr(data, m.expirationDuration)
	if e != nil {
		return e
	}

	m.Lock()
	m.items[key] = item
	m.Unlock()
	return nil
}

func (m *mapCache) Get(s string) (any, error) {
	m.RLock()
	item, ok := m.items[s]
	m.RUnlock()
	if !ok {
		return nil, errors.New("key does not exist")
	}

	if item.IsExpired(time.Now()) {
		return nil, errors.New("this data is expired")
	}
	return item.GetData(), nil
}

// Delete removes a key from the cache. Returns an error if the key does not exist.
func (m *mapCache) Delete(key string) error {
	m.Lock()
	defer m.Unlock()

	if _, ok := m.items[key]; !ok {
		return errors.New("key does not exist")
	}
	delete(m.items, key)
	return nil
}

func (m *mapCache) GetUnexpired() (map[string]any, error) {
	m.RLock()
	defer m.RUnlock()

	unExpired := make(map[string]any)

	now := time.Now()
	for k, item := range m.items {
		if !item.IsExpired(now) {
			unExpired[k] = item.GetData()
		}
	}

	return unExpired, nil
}
