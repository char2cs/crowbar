package hermesfake

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/ambient"
	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/rpc"
	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/session"

	"github.com/gorilla/websocket"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

const (
	listenAddress     = "127.0.0.1:0"
	urlScheme         = "ws://"
	readHeaderTimeout = 10 * time.Second
)

var ErrUnknownSession = errors.New("hermes: no such session")

type Gateway struct {
	script   script.Script
	deps     ambient.Deps
	listener net.Listener
	server   *http.Server
	handlers sync.WaitGroup
	workers  sync.WaitGroup

	mu       sync.Mutex
	closing  bool
	sessions map[string]*session.Session
	conns    map[*rpc.Conn]struct{}
	created  int

	serveErr error
}

func NewGateway(
	ctx context.Context,
	selected script.Script,
	deps ambient.Deps,
) (
	gateway *Gateway,
	err error,
) {
	if err = selected.Validate(); err != nil {
		return nil, fmt.Errorf("start gateway: %w", err)
	}
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", listenAddress)
	if err != nil {
		return nil, fmt.Errorf("start gateway: listen: %w", err)
	}
	gateway = &Gateway{
		script:   selected,
		deps:     deps,
		listener: listener,
		sessions: map[string]*session.Session{},
		conns:    map[*rpc.Conn]struct{}{},
	}
	gateway.server = &http.Server{Handler: http.HandlerFunc(gateway.accept), ReadHeaderTimeout: readHeaderTimeout}
	gateway.workers.Go(func() { gateway.serveErr = gateway.server.Serve(listener) })
	return gateway, nil
}

func (g *Gateway) URL() string {
	return urlScheme + g.listener.Addr().String()
}

func (g *Gateway) Announce(out io.Writer) error {
	line, err := json.Marshal(map[string]any{"url": g.URL(), "protocols": []string{}})
	if err != nil {
		return fmt.Errorf("announce gateway: %w", err)
	}
	if _, err = out.Write(append(line, '\n')); err != nil {
		return fmt.Errorf("announce gateway: %w", err)
	}
	return nil
}

func (g *Gateway) ListTools(
	ctx context.Context,
	sessionID string,
	server string,
) (
	names []string,
	err error,
) {
	found := g.session(sessionID)
	if found == nil {
		return nil, fmt.Errorf("list tools: %s: %w", sessionID, ErrUnknownSession)
	}
	client, err := found.Relay(ctx, server, g.deps.Spawn)
	if err != nil {
		return nil, fmt.Errorf("list tools: %w", err)
	}
	return client.Tools(ctx)
}

func (g *Gateway) Close() error {
	g.mu.Lock()
	g.closing = true
	g.mu.Unlock()
	closeErr := g.server.Close()
	g.DropConns()
	lostErr := g.LoseSessions()
	g.handlers.Wait()
	g.workers.Wait()
	if errors.Is(g.serveErr, http.ErrServerClosed) {
		g.serveErr = nil
	}
	return errors.Join(closeErr, g.serveErr, lostErr)
}

func (g *Gateway) accept(
	w http.ResponseWriter,
	r *http.Request,
) {
	upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	c := rpc.NewConn(ws)
	if !g.track(c) {
		c.Close()
		return
	}
	defer g.handlers.Done()
	defer g.untrack(c)
	g.serve(c)
}

func (g *Gateway) track(c *rpc.Conn) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.closing {
		return false
	}
	g.handlers.Add(1)
	g.conns[c] = struct{}{}
	return true
}

func (g *Gateway) untrack(c *rpc.Conn) {
	g.mu.Lock()
	delete(g.conns, c)
	g.mu.Unlock()
	c.Close()
}

func (g *Gateway) serve(c *rpc.Conn) {
	methods := g.methods()
	for {
		_, data, err := c.WebSocket.ReadMessage()
		if err != nil {
			return
		}
		var received rpc.Frame
		if json.Unmarshal(data, &received) != nil {
			continue
		}
		g.dispatch(c, methods, received)
	}
}

func (g *Gateway) dispatch(
	c *rpc.Conn,
	methods map[string]method,
	received rpc.Frame,
) {
	hasID := len(received.ID) > 0
	if hasID && received.Method == "" {
		c.Resolve(received)
		return
	}
	if !hasID {
		return
	}
	handle, known := methods[received.Method]
	outcome := rpc.Reply{Fail: &rpc.Failure{Code: rpc.CodeMethodMissing, Message: received.Method}}
	if known {
		outcome = handle(c, received.Params)
	}
	if err := c.Respond(received.ID, outcome); err == nil && outcome.After != nil {
		outcome.After()
	}
}

func (g *Gateway) session(id string) *session.Session {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.sessions[id]
}

func (g *Gateway) DropConns() {
	g.mu.Lock()
	open := make([]*rpc.Conn, 0, len(g.conns))
	for c := range g.conns {
		open = append(open, c)
	}
	g.mu.Unlock()
	for _, c := range open {
		c.Close()
	}
}

func (g *Gateway) LoseSessions() error {
	g.mu.Lock()
	lost := g.sessions
	g.sessions = map[string]*session.Session{}
	g.mu.Unlock()
	var errs []error
	for _, found := range lost {
		found.Abort()
		errs = append(errs, found.CloseRelays())
	}
	return errors.Join(errs...)
}
