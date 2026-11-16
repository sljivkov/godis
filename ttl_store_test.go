package main

import (
	"errors"
	"testing"
	"time"
)

func TestTTLStore_SetGet(t *testing.T) {
	s := NewTTLTTLStore(time.Minute)

	if err := s.Set("a", "1"); err != nil {
		t.Fatalf("Set() err = %v, want nil", err)
	}

	got, err := s.GetWithTTL("a")
	if err != nil || got != "1" {
		t.Errorf("GetWithTTL(\"a\") = %q, %v; want \"1\", nil", got, err)
	}
}

func TestTTLStore_GetMissingKey(t *testing.T) {
	s := NewTTLTTLStore(time.Minute)

	if _, err := s.GetWithTTL("x"); !errors.Is(err, ErrKeyDoesNotExist) {
		t.Errorf("GetWithTTL(\"x\") err = %v, want %v", err, ErrKeyDoesNotExist)
	}
}

func TestTTLStore_EmptyKey(t *testing.T) {
	s := NewTTLTTLStore(time.Minute)

	if err := s.Set("", "v"); !errors.Is(err, ErrEmptyKey) {
		t.Errorf("Set(\"\") err = %v, want %v", err, ErrEmptyKey)
	}
	if _, err := s.GetWithTTL(""); !errors.Is(err, ErrEmptyKey) {
		t.Errorf("GetWithTTL(\"\") err = %v, want %v", err, ErrEmptyKey)
	}
}

func TestTTLStore_ExpiredKey(t *testing.T) {
	s := NewTTLTTLStore(10 * time.Millisecond)
	s.Set("a", "1")

	time.Sleep(20 * time.Millisecond)

	if _, err := s.GetWithTTL("a"); !errors.Is(err, ErrKeyDoesNotExist) {
		t.Errorf("GetWithTTL(\"a\") err = %v, want %v", err, ErrKeyDoesNotExist)
	}
	if s.Len() != 0 {
		t.Errorf("expired key not removed, len = %d, want 0", s.Len())
	}
}
