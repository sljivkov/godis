package main

import "slices"

type Store struct {
	data map[string]string
}

func NewStore() *Store {
	return &Store{
		data: make(map[string]string),
	}
}

func (s *Store) Get(key string) (string, bool) {
	val, ok := s.data[key]
	return val, ok
}

func (s *Store) Keys() []string {
	res := make([]string, 0, len(s.data))
	for keys := range s.data {
		res = append(res, keys)
	}

	slices.Sort(res)

	return res
}

func (s *Store) Set(key, value string) {
	s.data[key] = value
}

func (s *Store) Delete(key string) {
	delete(s.data, key)
}

func (s *Store) Len() int {
	return len(s.data)
}

func (s *Store) Rename(oldKey, newKey string) {
	s.data[newKey] = s.data[oldKey]
	delete(s.data, oldKey)
}

func (s *Store) Pop(key string) (string, bool) {
	if val, ok := s.data[key]; ok {
		delete(s.data, key)
		return val, ok
	}

	return "", false
}
