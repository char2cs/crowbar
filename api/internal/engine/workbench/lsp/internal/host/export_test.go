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

type Call struct {
	Method string
	Params any
}

type Server struct {
	mu          sync.Mutex
	Result      json.RawMessage
	ReqErr      error
	NotErr      error
	SpawnErr    error
	Wedged      bool
	ReqCalls    []Call
	NotCalls    []Call
	DiagFn      func(domlsp.DiagnosticsEvent)
	ClosedN     int
	ReplayN     int
	ReplayErr   error
	ByMethod    map[string]json.RawMessage
	ErrByMethod map[string]error
	SemTok      semtok.Support
	Commands    map[string]bool
	CmdEdits    []json.RawMessage
}

func NewServer(
	Result string,
) *Server {
	return &Server{Result: json.RawMessage(Result)}
}

func (f *Server) Request(
	ctx context.Context,
	method string,
	params any,
) (
	raw json.RawMessage,
	err error,
) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ReqCalls = append(f.ReqCalls, Call{Method: method, Params: params})
	if f.Wedged {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if err, ok := f.ErrByMethod[method]; ok {
		return nil, err
	}
	if raw, ok := f.ByMethod[method]; ok {
		return raw, f.ReqErr
	}
	return f.Result, f.ReqErr
}

func (f *Server) SemanticTokens() semtok.Support {
	return f.SemTok
}

func (f *Server) CanExecute(
	command string,
) bool {
	return f.Commands[command]
}

func (f *Server) ExecuteCommand(
	ctx context.Context,
	params any,
) (
	Result json.RawMessage,
	edits []json.RawMessage,
	err error,
) {
	Result, err = f.Request(ctx, "workspace/executeCommand", params)
	return Result, f.CmdEdits, err
}

func (f *Server) Notify(
	_ context.Context,
	method string,
	params any,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.NotCalls = append(f.NotCalls, Call{Method: method, Params: params})
	return f.NotErr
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
	f.DiagFn = fn
}

func (f *Server) Replay(
	_ context.Context,
) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ReplayN++
	return f.ReplayErr
}

func (f *Server) ReplayCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.ReplayN
}

func (f *Server) OnExit(
	_ func(),
) {
}

func (f *Server) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ClosedN++
	return nil
}

func (f *Server) Requests() []Call {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]Call(nil), f.ReqCalls...)
}

func (f *Server) Notifies() []Call {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]Call(nil), f.NotCalls...)
}

func (f *Server) DiagCallback() func(domlsp.DiagnosticsEvent) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.DiagFn
}

func (f *Server) CloseCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.ClosedN
}
