package apiserve

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/live"
)

const (
	pushSessionKey = "session_id"
	pushCwdKey     = "cwd"
	pushTextKey    = "text"
)

type Push struct {
	Conns *live.RunnerConns
}

func NewPush(
	conns *live.RunnerConns,
) *Push {
	return &Push{Conns: conns}
}

func (p *Push) Push(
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
	conn, ok := p.Conns.Get(runnerID)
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
