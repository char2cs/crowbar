package hermesfake

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

var ErrTurnEnded = errors.New("hermes: the script ended the turn")

type turn struct {
	gateway    *Gateway
	conn       *conn
	session    *session
	generation string
	admission  string
	prompt     string

	opened    bool
	iteration int
	minted    int
	reply     string
}

func (t *turn) run(
	ctx context.Context,
	steps []script.Step,
) {
	defer t.session.end()
	err := t.emit(eventMessageStart, map[string]any{})
	if err == nil {
		err = t.execute(ctx, steps)
	}
	t.finish(err)
}

func (t *turn) finish(err error) {
	switch {
	case err == nil:
		t.complete(statusComplete, t.reply)
	case errors.Is(err, ErrTurnEnded):
		return
	case errors.Is(err, context.Canceled):
		t.complete(statusInterrupted, "")
	default:
		slog.Warn("hermes fake: turn failed", "session", t.session.id, "err", err)
	}
}

func (t *turn) complete(
	status string,
	text string,
) {
	err := t.emit(eventMessageComplete, map[string]any{"status": status, "text": text})
	if err != nil {
		slog.Debug("hermes fake: completion not delivered", "session", t.session.id, "err", err)
	}
}

func (t *turn) emit(
	kind string,
	payload any,
) error {
	return t.conn.notify(methodEvent, eventParams{
		Type:        kind,
		SessionID:   t.session.id,
		Generation:  t.generation,
		AdmissionID: t.admission,
		Payload:     payload,
	})
}

func (t *turn) openStep() error {
	if t.opened {
		return nil
	}
	t.opened = true
	t.iteration++
	return t.emit(eventAgentStep, map[string]any{"iteration": t.iteration})
}

func (t *turn) mint(prefix string) string {
	t.minted++
	return fmt.Sprintf("%s-%s-%d", prefix, t.admission, t.minted)
}

func (t *turn) pause(
	ctx context.Context,
	ms int,
) error {
	if ms <= 0 {
		return nil
	}
	return t.gateway.deps.Sleep(ctx, time.Duration(ms)*time.Millisecond)
}
