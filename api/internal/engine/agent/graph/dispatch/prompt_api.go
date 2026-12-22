package dispatch

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
)

const promptEvent = "prompt"

var errNoAPIConnection = errors.New("agent: runner has no api connection")

type promptAPI struct {
	conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
}

func (p promptAPI) Push(
	ctx context.Context,
	runnerID string,
	values map[string]string,
) error {
	conn, connected := p.conns.Get(runnerID)
	if !connected {
		return fmt.Errorf("agent: push to runner %s: %w", runnerID, errNoAPIConnection)
	}
	if _, err := conn.Driver.Dispatch(ctx, promptEvent, values); err != nil {
		return fmt.Errorf("agent: push to runner %s: %w", runnerID, err)
	}
	return nil
}

func (p promptAPI) Connected(
	runnerID string,
) bool {
	_, connected := p.conns.Get(runnerID)
	return connected
}
