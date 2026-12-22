package diagnostic_test

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/domain/lsp/span"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/diagnostic"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/pool"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/registry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/request"
)

type Emitter struct {
	mu      sync.Mutex
	signals []event.Signal
}

func (f *Emitter) Signal(
	sig event.Signal,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.signals = append(f.signals, sig)
}

func (f *Emitter) Emitted() []event.Signal {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]event.Signal(nil), f.signals...)
}

func Pos() span.Position {
	return span.Position{Line: 2, Character: 5}
}

const (
	Cwd         = "/threads/one"
	OtherCwd    = "/threads/two"
	Tree        = "/tree"
	GoFile      = "/tree/main.go"
	TestTimeout = 5 * time.Second
	NullResult  = `null`
)

type Rig struct {
	Requests *request.Forwarder[*Server]
	Diag     *diagnostic.Store
}

func NewRig(
	server *Server,
) *Rig {
	reg := registry.New(nil)
	mgr := pool.New(reg, spawnOf(server), foundOnPath)
	rg := &Rig{
		Requests: request.New(reg, mgr, TestTimeout),
		Diag:     diagnostic.New(),
	}
	mgr.OnDiagnostics(rg.Diag.Record)
	return rg
}

func foundOnPath(
	command string,
) (
	path string,
	err error,
) {
	return "/usr/bin/" + command, nil
}

func spawnOf(
	server *Server,
) func(context.Context, registry.ServerSpec, string) (*Server, error) {
	return func(context.Context, registry.ServerSpec, string) (*Server, error) {
		return server, nil
	}
}

type Server struct {
	mu     sync.Mutex
	result json.RawMessage
	diagFn func(domlsp.DiagnosticsEvent)
}

func NewServer(
	result string,
) *Server {
	return &Server{result: json.RawMessage(result)}
}

func (f *Server) Request(
	_ context.Context,
	_ string,
	_ any,
) (
	json.RawMessage,
	error,
) {
	return f.result, nil
}

func (f *Server) Initialize(
	_ context.Context,
	_ string,
) error {
	return nil
}

func (f *Server) OnDiagnostics(
	fn func(domlsp.DiagnosticsEvent),
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.diagFn = fn
}

func (f *Server) OnExit(
	_ func(),
) {
}

func (f *Server) Close() error {
	return nil
}

func (f *Server) DiagCallback() func(domlsp.DiagnosticsEvent) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.diagFn
}
