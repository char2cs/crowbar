package host_test

import (
	"context"
	"encoding/json"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/semtok"
)

const (
	Cwd         = "/threads/one"
	OtherCwd    = "/threads/two"
	Tree        = "/tree"
	GoFile      = "/tree/main.go"
	UnknownFile = "/tree/notes.unknownext"
	NullResult  = `null`
)

func FoundOnPath(
	command string,
) (
	path string,
	err error,
) {
	return "/usr/bin/" + command, nil
}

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

type Server struct {
	mu        sync.Mutex
	result    json.RawMessage
	diagFn    func(domlsp.DiagnosticsEvent)
	closedN   int
	replayN   int
	ReplayErr error
}

func NewServer(
	Result string,
) *Server {
	return &Server{result: json.RawMessage(Result)}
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

func (f *Server) SemanticTokens() semtok.Support {
	return semtok.Support{}
}

func (f *Server) CanExecute(
	_ string,
) bool {
	return false
}

func (f *Server) ExecuteCommand(
	_ context.Context,
	_ any,
) (
	json.RawMessage,
	[]json.RawMessage,
	error,
) {
	return f.result, nil, nil
}

func (f *Server) Notify(
	_ context.Context,
	_ string,
	_ any,
) error {
	return nil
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

func (f *Server) Replay(
	_ context.Context,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.replayN++
	return f.ReplayErr
}

func (f *Server) ReplayCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.replayN
}

func (f *Server) OnExit(
	_ func(),
) {
}

func (f *Server) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closedN++
	return nil
}

func (f *Server) DiagCallback() func(domlsp.DiagnosticsEvent) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.diagFn
}

func (f *Server) CloseCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.closedN
}
