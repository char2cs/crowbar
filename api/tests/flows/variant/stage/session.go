package stage

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/endpoint"
	"github.com/char2cs/crowbar/api/tests/flows/variant/ledger"
	"github.com/char2cs/crowbar/api/tests/flows/variant/observe"
	"github.com/char2cs/crowbar/api/tests/flows/variant/operator"
	"github.com/char2cs/crowbar/api/tests/flows/variant/volume"
)

var ErrUnknownHost = errors.New("variant: no such host in this session")

type Session struct {
	Version    daemon.APIVersion
	Root       string
	Scope      *ledger.Scope
	Resolver   endpoint.Resolver
	Link       endpoint.Link
	Device     endpoint.Link
	Streams    endpoint.Streams
	Commands   endpoint.Commands
	Hosts      map[string]endpoint.Host
	Faults     operator.Faults
	Health     endpoint.Health
	Shell      desk.Shell
	Engine     observe.Clock
	Extensions operator.Extensions
	Disk       volume.Filler
	Keep       func() error
	Close      func(ctx context.Context) error
}

func (s Session) Target(
	name string,
) (
	host endpoint.Host,
	err error,
) {
	if name == "" {
		return endpoint.Host{Link: s.Link, Commands: s.Commands}, nil
	}
	host, found := s.Hosts[name]
	if !found {
		return endpoint.Host{}, fmt.Errorf("target host %q: %w", name, ErrUnknownHost)
	}
	return host, nil
}
