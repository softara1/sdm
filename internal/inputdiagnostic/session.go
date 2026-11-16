//go:build inputdiagnostic

// Package inputdiagnostic owns the disposable state of the input-only check.
// It never uses or imports the normal application's startup path.
package inputdiagnostic

import (
	"munazzil/engine"
	"os"
	"path/filepath"
	"sync"
)

type Session struct {
	Root     string
	Manager  *engine.Manager
	once     sync.Once
	closeErr error
}

func Open() (*Session, error) {
	root, err := os.MkdirTemp("", "Munazzil-InputCheck-")
	if err != nil {
		return nil, err
	}
	m, err := engine.NewManager(filepath.Join(root, "config"), filepath.Join(root, "downloads"))
	if err != nil {
		os.RemoveAll(root)
		return nil, err
	}
	// No normal settings load, interrupted-download resume, URL registration,
	// downloads, single-instance lock, startup registration or shell integration.
	return &Session{Root: root, Manager: m}, nil
}
func (s *Session) Close() error {
	s.once.Do(func() { s.Manager.Close(); s.closeErr = os.RemoveAll(s.Root) })
	return s.closeErr
}
