package manager

import (
	"errors"
	"os/exec"
	"sync"
	"time"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/registry"
)

const (
	initializeTimeout = 30 * time.Second
	poolKeySeparator  = "|"
)

var ErrNoServer = errors.New("lsp manager: no server for file")

type Manager[S Server] struct {
	reg        registry.Registry
	spawn      SpawnFunc[S]
	lookPath   lookPathFunc
	mu         sync.Mutex
	pool       map[string]*entry[S]
	onDiag     func(domlsp.DiagnosticsEvent)
	onRelEmpty func(cwd string)
}

func New[S Server](
	reg registry.Registry,
	spawn SpawnFunc[S],
	opts ...Option,
) *Manager[S] {
	s := settings{lookPath: exec.LookPath}
	for _, opt := range opts {
		opt(&s)
	}
	return &Manager[S]{
		reg:      reg,
		spawn:    spawn,
		lookPath: s.lookPath,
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
