package main

import (
	"log/slog"
	"time"

	"github.com/sljivkov/godis/store"
)

// Compile-time check: LoggingMiddleware must satisfy store.Storer.
var _ store.Storer = (*LoggingMiddleware)(nil)

// LoggingMiddleware wraps a Storer and logs every call before passing it through.
type LoggingMiddleware struct {
	inner  store.Storer
	logger *slog.Logger
}

func NewLoggingMiddleware(inner store.Storer, logger *slog.Logger) *LoggingMiddleware {
	return &LoggingMiddleware{
		inner:  inner,
		logger: logger.With("component", "store"),
	}
}

func (m *LoggingMiddleware) Get(key string) (string, error) {
	start := time.Now()
	val, err := m.inner.Get(key)
	m.log("get", key, start, err)
	return val, err
}

func (m *LoggingMiddleware) Set(key, value string) error {
	start := time.Now()
	err := m.inner.Set(key, value)
	m.log("set", key, start, err)
	return err
}

// func (m *LoggingMiddleware) Delete(key string) error {
// 	start := time.Now()
// 	err := m.inner.Delete(key)
// 	m.log("delete", key, start, err)
// 	return err
// }
//
// func (m *LoggingMiddleware) Len() int {
// 	return m.inner.Len()
// }
//
// func (m *LoggingMiddleware) Keys() []int {
// 	return m.inner.Keys()
// }

// log writes one line per call: Debug on success, Warn on error.
// Values are not logged — they can be large or sensitive.
func (m *LoggingMiddleware) log(op, key string, start time.Time, err error) {
	attrs := []any{"op", op, "key", key, "took", time.Since(start)}
	if err != nil {
		m.logger.Warn("store call failed", append(attrs, "err", err)...)
		return
	}
	m.logger.Debug("store call", attrs...)
}
