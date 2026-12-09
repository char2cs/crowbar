package lifecycle

import "context"

const (
	pushSessionKey = "session_id"
	pushCwdKey     = "cwd"
	pushTextKey    = "text"
)

type ApiservePush struct {
	conns *RunnerConns
}

func NewApiservePush(
	conns *RunnerConns,
) *ApiservePush {
	return &ApiservePush{conns: conns}
}

func (p *ApiservePush) Push(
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
