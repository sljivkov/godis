// Package ttl for time to live store
package ttl

import (
	"slices"
	"time"

	"github.com/sljivkov/godis/store"
)

type TTLStore struct {
	data map[string]ttlEntry
	ttl  time.Duration
}

type ttlEntry struct {
	value     string
	expiresAt time.Time
}

func NewTTLTTLStore(ttl time.Duration) *TTLStore {
	return &TTLStore{
		data: make(map[string]ttlEntry),
		ttl:  ttl,
	}
}

func (s *TTLStore) GetWithTTL(key string) (string, error) {
	if key == "" {
		return "", store.ErrEmptyKey
	}

	entry, ok := s.data[key]
	if !ok || time.Now().After(entry.expiresAt) {
		delete(s.data, key)
		return "", store.ErrKeyDoesNotExist
	}

	return entry.value, nil
}

func (s *TTLStore) Keys() []string {
	res := make([]string, 0, len(s.data))
	for keys := range s.data {
		res = append(res, keys)
	}

	slices.Sort(res)

	return res
}

func (s *TTLStore) Set(key, value string) error {
	if key == "" {
		return store.ErrEmptyKey
	}

	ttlEntry := ttlEntry{
		value:     value,
		expiresAt: time.Now().Add(s.ttl),
	}

	s.data[key] = ttlEntry
	return nil
}

func (s *TTLStore) Delete(key string) { delete(s.data, key) }

func (s *TTLStore) Len() int { return len(s.data) }

func (s *TTLStore) Rename(oldKey, newKey string) {
	if oldKey == newKey {
		return
	}

	if val, ok := s.data[oldKey]; ok {
		s.data[newKey] = val
		delete(s.data, oldKey)
	}
}

func (s *TTLStore) Pop(key string) (string, bool) {
	if ttlEntry, ok := s.data[key]; ok {
		delete(s.data, key)
		return ttlEntry.value, ok
	}

	return "", false
}
