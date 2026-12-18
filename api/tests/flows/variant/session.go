package variant

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
)

var ErrUnknownHost = errors.New("variant: no such host in this session")

type Session struct {
	Version    daemon.APIVersion
	Root       string
	Scope      *Scope
	Resolver   Resolver
	Link       Link
	Device     Link
	Streams    Streams
	Commands   Commands
	Hosts      map[string]Host
	Faults     Faults
	Health     Health
	Shell      Shell
	Engine     Clock
	Extensions Extensions
	Keep       func() error
	Close      func(ctx context.Context) error
}

func (s Session) target(
	name string,
) (
	host Host,
	err error,
) {
	if name == "" {
		return Host{Link: s.Link, Commands: s.Commands}, nil
	}
	host, found := s.Hosts[name]
	if !found {
		return Host{}, fmt.Errorf("target host %q: %w", name, ErrUnknownHost)
	}
	return host, nil
}
