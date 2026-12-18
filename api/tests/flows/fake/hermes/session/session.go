package session

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/mcp"
	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/peer"
)

var ErrUnknownServer = errors.New("hermes: the session has no such MCP server")

type Session struct {
	ID      string
	Editor  string
	servers []peer.Server

	mu         sync.Mutex
	running    bool
	turns      int
	generation string
	cancel     context.CancelFunc
	relays     map[string]*mcp.McpClient
}

func NewSession(
	id string,
	editor string,
	servers []peer.Server,
) *Session {
	return &Session{ID: id, Editor: editor, servers: servers, relays: map[string]*mcp.McpClient{}}
}

func (s *Session) Begin(cancel context.CancelFunc) (
	generation string,
	admission string,
	started bool,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		return "", "", false
	}
	s.running = true
	s.turns++
	s.generation = fmt.Sprintf("gen-%d", s.turns)
	s.cancel = cancel
	return s.generation, fmt.Sprintf("adm-%d", s.turns), true
}

func (s *Session) End() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.running = false
	s.cancel = nil
}

func (s *Session) Interrupt(generation string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.running || s.generation != generation {
		return false
	}
	s.cancel()
	return true
}

func (s *Session) Relay(
	ctx context.Context,
	name string,
	spawn peer.Spawner,
) (
	client *mcp.McpClient,
	err error,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if client = s.relays[name]; client != nil {
		return client, nil
	}
	index := slices.IndexFunc(s.servers, func(server peer.Server) bool { return server.Name == name })
	if index < 0 {
		return nil, fmt.Errorf("relay %s: %w", name, ErrUnknownServer)
	}
	peer, err := spawn(context.WithoutCancel(ctx), s.servers[index])
	if err != nil {
		return nil, err
	}
	if client, err = mcp.OpenMCP(ctx, peer); err != nil {
		return nil, fmt.Errorf("relay %s: %w", name, err)
	}
	s.relays[name] = client
	return client, nil
}

func (s *Session) FirstServer() string {
	if len(s.servers) == 0 {
		return ""
	}
	return s.servers[0].Name
}

func (s *Session) Abort() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *Session) CloseRelays() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var errs []error
	for name, client := range s.relays {
		errs = append(errs, client.Close())
		delete(s.relays, name)
	}
	return errors.Join(errs...)
}
