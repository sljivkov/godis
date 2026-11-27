// Package store an interface for multiple stores
package store

import "errors"

var (
	ErrKeyDoesNotExist = errors.New("key does not exists")
	ErrEmptyKey        = errors.New("key can't be empty string")
	ErrOutOfCapacity   = errors.New("out of capacity")
)

type Storer interface {
	Get(key string) (string, error)
	Set(key, value string) error
	// Delete(key string) error
	// Len() int
	// Keys() []int
}
