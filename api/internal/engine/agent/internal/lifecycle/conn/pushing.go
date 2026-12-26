package conn

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
)

const (
	promptEvent    = "prompt"
	pushSessionKey = "session_id"
	pushCwdKey     = "cwd"
	pushTextKey    = "text"
)

type pushing struct {
	conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
}

func NewPush(
	conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]],
) Push {
	return &pushing{conns: conns}
}

func (p *pushing) Push(
	ctx context.Context,
	runnerID string,
	sessionID string,
	cwd string,
	text string,
) (
	usedSessionID string,
	ok bool,
	err error,
) {
	conn, ok := p.conns.Get(runnerID)
	if !ok {
		return "", false, nil
	}
	result, err := conn.Driver.Dispatch(ctx, promptEvent, map[string]string{
		pushSessionKey: sessionID,
		pushCwdKey:     cwd,
		pushTextKey:    text,
	})
	if err != nil {
		return "", true, err
	}
	return result[pushSessionKey], true, nil
}
