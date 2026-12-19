package manager

import (
	"errors"
	"sync"
	"time"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/registry"
)

const (
	initializeTimeout = 30 * time.Second
	poolKeySeparator  = "|"
)

var ErrNoServer = errors.New("lsp manager: no server for file")

type Manager[S launch.Server] struct {
	reg        registry.Registry
	spawn      launch.SpawnFunc[S]
	lookPath   launch.LookPath
	mu         sync.Mutex
	pool       map[string]*entry[S]
	onDiag     func(domlsp.DiagnosticsEvent)
	onRelEmpty func(cwd string)
}

func New[S launch.Server](
	reg registry.Registry,
	spawn launch.SpawnFunc[S],
	lookPath launch.LookPath,
) *Manager[S] {
	return &Manager[S]{
		reg:      reg,
		spawn:    spawn,
		lookPath: lookPath,
		pool:     make(map[string]*entry[S]),
	}
}

func poolKey(
	cwd string,
	languageID string,
) string {
	return cwd + poolKeySeparator + languageID
}

func (m *Manager[S]) OnDiagnostics(
	fn func(domlsp.DiagnosticsEvent),
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onDiag = fn
}

func (m *Manager[S]) OnReleaseEmpty(
	fn func(cwd string),
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onRelEmpty = fn
}
