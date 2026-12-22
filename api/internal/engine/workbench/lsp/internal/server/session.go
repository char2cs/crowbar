package server

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/inbound"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/semtok"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/server/internal/capability"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/server/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/server/internal/transport"
)

const (
	jsonRPCVersion      = "2.0"
	methodInitialize    = "initialize"
	methodInitialized   = "initialized"
	rootFolderName      = "root"
	closeReplacedAction = "close replaced transport"
)

var ErrClosed = errors.New("server: closed")

var ErrNoSpawn = errors.New("server: no spawn closure")

var ErrReplaced = errors.New("server: transport replaced")

func New(
	ctx context.Context,
	command string,
	args []string,
	dir string,
	initOptions map[string]any,
) (
	*Session,
	error,
) {
	s := newSession(initOptions)
	s.spawn = transport.Command(command, args, dir, s.handleProcessExit)
	conn, err := s.spawn(ctx)
	if err != nil {
		return nil, err
	}
	s.swapTransport(conn)
	return s, nil
}

type Session struct {
	spawn transport.Spawn

	mu           sync.Mutex
	transport    io.ReadWriteCloser
	nextID       int
	waiters      map[int]chan waiterResult
	onDiag       func(lsp.DiagnosticsEvent)
	onExit       func()
	closed       bool
	rootDir      string
	openParams   map[string]json.RawMessage
	initOptions  map[string]any
	features     capability.Features
	commandEdits *[]json.RawMessage
	execMu       sync.Mutex

	writeMu sync.Mutex
	docs    *openDocuments
	loops   sync.WaitGroup
}

func newSession(
	initOptions map[string]any,
) *Session {
	return &Session{
		waiters:     make(map[int]chan waiterResult),
		openParams:  make(map[string]json.RawMessage),
		docs:        newOpenDocuments(),
		initOptions: initOptions,
	}
}

func (s *Session) OpenDocs() []string {
	return s.docs.List()
}

func (s *Session) Initialize(
	ctx context.Context,
	rootDir string,
) error {
	s.mu.Lock()
	s.rootDir = rootDir
	s.mu.Unlock()
	return s.handshake(ctx, rootDir)
}

func (s *Session) handshake(
	ctx context.Context,
	rootDir string,
) error {
	rootURI := inbound.URIFromPath(rootDir)
	params := map[string]any{
		"processId":        os.Getpid(),
		"rootUri":          rootURI,
		"capabilities":     capability.Client(),
		"workspaceFolders": []any{map[string]any{"uri": rootURI, "name": rootFolderName}},
	}
	if len(s.initOptions) > 0 {
		params["initializationOptions"] = s.initOptions
	}
	result, err := s.Request(ctx, methodInitialize, params)
	if err != nil {
		return fmt.Errorf("initialize: %w", err)
	}
	if err := s.recordFeatures(result); err != nil {
		return err
	}
	return s.Notify(ctx, methodInitialized, map[string]any{})
}

func (s *Session) SemanticTokens() semtok.Support {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.features.SemTok
}

func (s *Session) CanExecute(
	command string,
) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.features.Commands[command]
}

func (s *Session) OnDiagnostics(
	fn func(lsp.DiagnosticsEvent),
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onDiag = fn
}

func (s *Session) OnExit(
	fn func(),
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onExit = fn
}

func (s *Session) handleProcessExit() {
	s.mu.Lock()
	fn := s.onExit
	s.mu.Unlock()
	if fn != nil {
		fn()
	}
}

func (s *Session) Request(
	ctx context.Context,
	method string,
	params any,
) (
	json.RawMessage,
	error,
) {
	raw, err := marshalParams(params)
	if err != nil {
		return nil, err
	}

	id, ch, err := s.register()
	if err != nil {
		return nil, err
	}
	defer s.unregister(id)

	req := protocol.Request{
		JSONRPC: jsonRPCVersion,
		ID:      id,
		Method:  method,
		Params:  raw,
	}
	if err := s.write(req); err != nil {
		return nil, err
	}
	return s.await(ctx, ch)
}

func (s *Session) await(
	ctx context.Context,
	ch chan waiterResult,
) (
	json.RawMessage,
	error,
) {
	select {
	case <-ctx.Done():
		return nil, fmt.Errorf("request: ctx: %w", ctx.Err())
	case res, ok := <-ch:
		if !ok {
			return nil, ErrClosed
		}
		return resultOf(res)
	}
}

func resultOf(
	res waiterResult,
) (
	json.RawMessage,
	error,
) {
	if res.err != nil {
		return nil, res.err
	}
	if res.resp.Error != nil {
		return nil, fmt.Errorf("request: rpc error %d: %s", res.resp.Error.Code, res.resp.Error.Message)
	}
	return res.resp.Result, nil
}

func (s *Session) Notify(
	ctx context.Context,
	method string,
	params any,
) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("notify: ctx: %w", err)
	}
	raw, err := marshalParams(params)
	if err != nil {
		return err
	}
	s.trackDoc(method, raw)

	notif := protocol.Notification{
		JSONRPC: jsonRPCVersion,
		Method:  method,
		Params:  raw,
	}
	return s.write(notif)
}

func (s *Session) Close() error {
	conn, waiters, first := s.shutdown()
	if !first {
		return nil
	}
	failWaiters(waiters, ErrClosed)
	err := conn.Close()
	s.loops.Wait()
	return err
}

func (s *Session) shutdown() (
	conn io.ReadWriteCloser,
	waiters map[int]chan waiterResult,
	first bool,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil, nil, false
	}
	s.closed = true
	waiters = s.waiters
	s.waiters = make(map[int]chan waiterResult)
	return s.transport, waiters, true
}

func failWaiters(
	waiters map[int]chan waiterResult,
	err error,
) {
	for _, ch := range waiters {
		ch <- waiterResult{err: err}
		close(ch)
	}
}

func (s *Session) register() (
	id int,
	ch chan waiterResult,
	err error,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return 0, nil, ErrClosed
	}
	s.nextID++
	ch = make(chan waiterResult, 1)
	s.waiters[s.nextID] = ch
	return s.nextID, ch, nil
}

func (s *Session) unregister(
	id int,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.waiters, id)
}

func (s *Session) write(
	payload any,
) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("write: marshal: %w", err)
	}

	s.mu.Lock()
	closed := s.closed
	conn := s.transport
	s.mu.Unlock()
	if closed {
		return ErrClosed
	}

	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if err := protocol.WriteMessage(conn, raw); err != nil {
		return fmt.Errorf("write: %w", err)
	}
	return nil
}

func (s *Session) swapTransport(
	conn io.ReadWriteCloser,
) {
	reader := bufio.NewReader(conn)

	s.mu.Lock()
	old := s.transport
	s.transport = conn
	waiters := s.waiters
	s.waiters = make(map[int]chan waiterResult)
	s.mu.Unlock()

	failWaiters(waiters, ErrReplaced)
	if old != nil {
		closeLogged(closeReplacedAction, old)
	}
	s.loops.Go(func() {
		s.readLoop(reader)
	})
}

func marshalParams(
	params any,
) (
	json.RawMessage,
	error,
) {
	if params == nil {
		return nil, nil
	}
	raw, err := json.Marshal(params)
	if err != nil {
		return nil, fmt.Errorf("params: marshal: %w", err)
	}
	return raw, nil
}

func (s *Session) recordFeatures(
	result json.RawMessage,
) error {
	features, err := capability.FromInitialize(result)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.features = features
	s.mu.Unlock()
	return nil
}

func closeLogged(
	what string,
	c io.Closer,
) {
	if err := c.Close(); err != nil {
		slog.Warn("lsp: "+what, "err", err)
	}
}
