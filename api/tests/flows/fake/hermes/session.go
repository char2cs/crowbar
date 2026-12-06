package hermesfake

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
)

var ErrUnknownServer = errors.New("hermes: the session has no such MCP server")

type session struct {
	id      string
	editor  string
	servers []Server

	mu         sync.Mutex
	running    bool
	turns      int
	generation string
	cancel     context.CancelFunc
	relays     map[string]*mcpClient
}

func newSession(
	id string,
	editor string,
	servers []Server,
) *session {
	return &session{id: id, editor: editor, servers: servers, relays: map[string]*mcpClient{}}
}

func (s *session) begin(cancel context.CancelFunc) (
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

func (s *session) end() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.running = false
	s.cancel = nil
}

func (s *session) interrupt(generation string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.running || s.generation != generation {
		return false
	}
	s.cancel()
	return true
}

func (s *session) relay(
	ctx context.Context,
	name string,
	spawn Spawner,
) (
	client *mcpClient,
	err error,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if client = s.relays[name]; client != nil {
		return client, nil
	}
	index := slices.IndexFunc(s.servers, func(server Server) bool { return server.Name == name })
	if index < 0 {
		return nil, fmt.Errorf("relay %s: %w", name, ErrUnknownServer)
	}
	peer, err := spawn(context.WithoutCancel(ctx), s.servers[index])
	if err != nil {
		return nil, err
	}
	if client, err = openMCP(ctx, peer); err != nil {
		return nil, fmt.Errorf("relay %s: %w", name, err)
	}
	s.relays[name] = client
	return client, nil
}

func (s *session) firstServer() string {
	if len(s.servers) == 0 {
		return ""
	}
	return s.servers[0].Name
}

func (s *session) abort() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancel != nil {
		s.cancel()
	}
}

func (s *session) closeRelays() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var errs []error
	for name, client := range s.relays {
		errs = append(errs, client.close())
		delete(s.relays, name)
	}
	return errors.Join(errs...)
}
