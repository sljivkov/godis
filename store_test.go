package main

import (
	"reflect"
	"testing"
)

func TestKeys_ReturnsAllKeysSorted(t *testing.T) {
	store := NewStore()
	store.Set("char", "3")
	store.Set("apl", "1")
	store.Set("bravo", "2")

	got := store.Keys()
	want := []string{"apl", "bravo", "char"}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("Keys() = %v, want %v", got, want)
	}
}

func TestSetGet_RoundTrip(t *testing.T) {
	t.Skip()
}

func TestDelete(t *testing.T) {
	tests := []struct {
		name      string
		setup     map[string]string
		deleteKey string
		wantLen   int
	}{
		{"deletes existing key", map[string]string{"a": "1", "b": "2"}, "a", 1},
		{"no-op on missing key", map[string]string{"a": "1"}, "x", 1},
		{"deletes last remaining key", map[string]string{"a": "1"}, "a", 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := NewStore()
			for k, v := range tc.setup {
				store.Set(k, v)
			}

			store.Delete(tc.deleteKey)

			if got := store.Len(); got != tc.wantLen {
				t.Errorf("after Delete(%q): Len() = %d, want %d", tc.deleteKey, got, tc.wantLen)
			}

			if _, ok := store.Get(tc.deleteKey); ok {
				t.Errorf("after Delete(%q): key present", tc.deleteKey)
			}
		})
	}
}

func TestRename(t *testing.T) {
	tests := []struct {
		name    string
		initial map[string]string
		oldKey  string
		newKey  string
		want    map[string]string
	}{
		{
			name:    "rename existing key",
			initial: map[string]string{"a": "1"},
			oldKey:  "a",
			newKey:  "b",
			want:    map[string]string{"b": "1"},
		},
		{
			name:    "overwrite existing new key",
			initial: map[string]string{"a": "1", "b": "2"},
			oldKey:  "a",
			newKey:  "b",
			want:    map[string]string{"b": "1"},
		},
		{
			name:    "other keys untouched",
			initial: map[string]string{"a": "1", "c": "3"},
			oldKey:  "a",
			newKey:  "b",
			want:    map[string]string{"b": "1", "c": "3"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewStore()
			for k, v := range tt.initial {
				s.Set(k, v)
			}

			s.Rename(tt.oldKey, tt.newKey)

			if s.Len() != len(tt.want) {
				t.Fatalf("len = %d, want %d", s.Len(), len(tt.want))
			}
			for k, want := range tt.want {
				got, ok := s.Get(k)
				if !ok || got != want {
					t.Errorf("Get(%q) = %q, %v; want %q, true", k, got, ok, want)
				}
			}
		})
	}
}

func TestPop(t *testing.T) {
	tests := []struct {
		name    string
		initial map[string]string
		key     string
		wantVal string
		wantOk  bool
		wantLen int
	}{
		{
			name:    "pop existing key",
			initial: map[string]string{"a": "1", "b": "2"},
			key:     "a",
			wantVal: "1",
			wantOk:  true,
			wantLen: 1,
		},
		{
			name:    "pop missing key",
			initial: map[string]string{"a": "1"},
			key:     "x",
			wantVal: "",
			wantOk:  false,
			wantLen: 1,
		},
		{
			name:    "pop key with empty value",
			initial: map[string]string{"a": ""},
			key:     "a",
			wantVal: "",
			wantOk:  true,
			wantLen: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewStore()
			for k, v := range tt.initial {
				s.Set(k, v)
			}

			got, ok := s.Pop(tt.key)

			if got != tt.wantVal || ok != tt.wantOk {
				t.Errorf("Pop(%q) = %q, %v; want %q, %v", tt.key, got, ok, tt.wantVal, tt.wantOk)
			}
			if s.Len() != tt.wantLen {
				t.Errorf("len = %d, want %d", s.Len(), tt.wantLen)
			}
		})
	}
}
