package turn

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/ambient"
	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/rpc"
	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/session"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/sequence"
)

var ErrTurnEnded = errors.New("hermes: the script ended the turn")

type lifecycle interface {
	DropConns()
	LoseSessions() error
}

type Turn struct {
	Gateway    lifecycle
	Deps       ambient.Deps
	Conn       *rpc.Conn
	Session    *session.Session
	Generation string
	Admission  string
	Prompt     string

	opened    bool
	iteration int
	minted    int
	reply     string
}

func (t *Turn) Run(
	ctx context.Context,
	steps []sequence.Step,
) {
	defer t.Session.End()
	err := t.emit(rpc.EventMessageStart, map[string]any{})
	if err == nil {
		err = t.execute(ctx, steps)
	}
	t.finish(err)
}

func (t *Turn) finish(err error) {
	switch {
	case err == nil:
		t.complete(rpc.StatusComplete, t.reply)
	case errors.Is(err, ErrTurnEnded):
		return
	case errors.Is(err, context.Canceled):
		t.complete(rpc.StatusInterrupted, "")
	default:
		slog.Warn("hermes fake: turn failed", "session", t.Session.ID, "err", err)
	}
}

func (t *Turn) complete(
	status string,
	text string,
) {
	err := t.emit(rpc.EventMessageComplete, map[string]any{"status": status, "text": text})
	if err != nil {
		slog.Debug("hermes fake: completion not delivered", "session", t.Session.ID, "err", err)
	}
}

func (t *Turn) emit(
	kind string,
	payload any,
) error {
	return t.Conn.Notify(rpc.MethodEvent, rpc.EventParams{
		Type:        kind,
		SessionID:   t.Session.ID,
		Generation:  t.Generation,
		AdmissionID: t.Admission,
		Payload:     payload,
	})
}

func (t *Turn) openStep() error {
	if t.opened {
		return nil
	}
	t.opened = true
	t.iteration++
	return t.emit(rpc.EventAgentStep, map[string]any{"iteration": t.iteration})
}

func (t *Turn) mint(prefix string) string {
	t.minted++
	return fmt.Sprintf("%s-%s-%d", prefix, t.Admission, t.minted)
}

func (t *Turn) pause(
	ctx context.Context,
	ms int,
) error {
	if ms <= 0 {
		return nil
	}
	return t.Deps.Sleep(ctx, time.Duration(ms)*time.Millisecond)
}
