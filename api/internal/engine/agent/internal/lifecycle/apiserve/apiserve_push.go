package apiserve

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
)

const (
	pushSessionKey = "session_id"
	pushCwdKey     = "cwd"
	pushTextKey    = "text"
)

type Push interface {
	Push(
		ctx context.Context,
		runnerID string,
		sessionID string,
		cwd string,
		text string,
	) (
		usedSessionID string,
		ok bool,
		err error,
	)
}

type push struct {
	conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]]
}

func NewPush(
	conns registry.Conns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]],
) Push {
	return &push{conns: conns}
}

func (p *push) Push(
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
