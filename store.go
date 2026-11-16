package main

import (
	"encoding/base64"
	"errors"
	"slices"
)

var (
	ErrKeyDoesNotExist = errors.New("key does not exists")
	ErrEmptyKey        = errors.New("key can't be empty string")
	ErrOutOfCapacity   = errors.New("out of capacity")
)

type Store struct {
	data     map[string]string
	capacity int
}

func NewStore(capacity int) *Store {
	return &Store{
		data:     make(map[string]string),
		capacity: capacity,
	}
}

func (s *Store) SetKeyWithEncryption(key, val string) (string, error) {
	encoded := base64.StdEncoding.EncodeToString([]byte(val))
	if err := s.Set(key, encoded); err != nil {
		return "", err
	}
	return s.Get(key)
}

func (s *Store) Get(key string) (string, error) {
	if key == "" {
		return "", ErrEmptyKey
	}

	val, ok := s.data[key]
	if !ok {
		return "", ErrKeyDoesNotExist
	}
	return val, nil
}

func (s *Store) Keys() []string {
	res := make([]string, 0, len(s.data))
	for keys := range s.data {
		res = append(res, keys)
	}

	slices.Sort(res)

	return res
}

func (s *Store) Set(key, value string) error {
	if key == "" {
		return ErrEmptyKey
	}

	_, exists := s.data[key]

	if s.Len() >= s.capacity && !exists && s.capacity > 0 {
		return ErrOutOfCapacity
	}

	s.data[key] = value
	return nil
}

func (s *Store) Delete(key string) {
	delete(s.data, key)
}

func (s *Store) Len() int {
	return len(s.data)
}

func (s *Store) Rename(oldKey, newKey string) {
	if oldKey == newKey {
		return
	}

	if val, ok := s.data[oldKey]; ok {
		s.data[newKey] = val
		delete(s.data, oldKey)
	}
}

func (s *Store) Pop(key string) (string, bool) {
	if val, ok := s.data[key]; ok {
		delete(s.data, key)
		return val, ok
	}

	return "", false
}
