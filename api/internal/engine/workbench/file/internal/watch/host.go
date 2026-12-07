package watch

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type Host struct {
	build      FileProcFactory
	dispatcher Dispatcher

	mu      sync.Mutex
	watches map[string]*hostWatch
	closed  bool
}

func NewHost(
	dispatcher Dispatcher,
	build FileProcFactory,
) *Host {
	return &Host{
		build:      build,
		dispatcher: dispatcher,
		watches:    make(map[string]*hostWatch),
	}
}

func (m *Host) Watch(
	ctx context.Context,
	path string,
) error {
	hw := &hostWatch{}
	hw.current.Store(true)
	hw.proc = m.build(path, m.emitter(ctx, path, hw))
	previous, err := m.register(path, hw)
	if err != nil {
		return err
	}
	if previous != nil {
		previous.stop()
	}
	startErr := hw.proc.Start(ctx)
	if startErr == nil {
		return nil
	}
	slog.WarnContext(ctx, "watch: host document", "path", path, "err", startErr)
	m.forget(path, hw)
	if errors.Is(startErr, ErrWatchLimit) {
		return &problem.Error{Code: problem.WatchLimit, Message: "watch: host document", Err: startErr}
	}
	return fmt.Errorf("watch: host document: %w", startErr)
}

func (m *Host) Unwatch(
	path string,
) {
	m.mu.Lock()
	hw, ok := m.watches[path]
	delete(m.watches, path)
	m.mu.Unlock()
	if ok {
		hw.stop()
	}
}

func (m *Host) Close() {
	m.mu.Lock()
	m.closed = true
	watches := m.watches
	m.watches = make(map[string]*hostWatch)
	m.mu.Unlock()
	for _, hw := range watches {
		hw.stop()
	}
}

func (m *Host) register(
	path string,
	hw *hostWatch,
) (
	previous *hostWatch,
	err error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return nil, ErrClosed
	}
	previous = m.watches[path]
	m.watches[path] = hw
	return previous, nil
}

func (m *Host) forget(
	path string,
	hw *hostWatch,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.watches[path] == hw {
		delete(m.watches, path)
	}
	hw.current.Store(false)
}

func (m *Host) emitter(
	ctx context.Context,
	path string,
	hw *hostWatch,
) func(domain.FileChangeType) {
	return func(change domain.FileChangeType) {
		if !hw.current.Load() {
			return
		}
		m.dispatcher.OnFileChange(ctx, domain.FileChangeEvent{
			Type:      change,
			Authority: domain.DocumentAuthorityHost,
			Path:      path,
		})
	}
}
