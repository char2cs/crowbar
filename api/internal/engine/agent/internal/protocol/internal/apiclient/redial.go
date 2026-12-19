package apiclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiframe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apilink"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apistate"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiwire"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/jsonrpcconn"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const (
	lostReason  = "connection lost before the turn finished"
	pathBarred  = "[]{}()<>=*|:@#"
	pathDivider = "."
)

var errClosed = errors.New("apidriver: driver closed")

type redialer struct {
	spec    *descriptor.Descriptor
	out     chan apiframe.Event
	mem     *apistate.Memory
	turn    *apistate.Turn
	link    *apilink.Link
	session *session
	dial    apiwire.Dial
	policy  apiwire.Reconnect
}

func (r *redialer) afterDrop(
	ctx context.Context,
	dead *apiwire.Wire,
) *apiwire.Wire {
	if r.dial == nil {
		return nil
	}
	if dead.Overflowed() || ctx.Err() != nil {
		return nil
	}
	if err := dead.Close(); err != nil {
		slog.WarnContext(ctx, "apidriver: close dropped transport", "provider", r.spec.ID, "err", err)
	}
	sessionID := r.mem.SessionID()
	lastEvent, interrupted := r.turn.TakeInterrupted()
	slog.WarnContext(ctx, "apidriver: transport dropped; redialing",
		"provider", r.spec.ID, "turn_interrupted", interrupted)
	if interrupted && !emit(ctx, r.out, r.failure(ctx, sessionID)) {
		return nil
	}
	return r.withBackoff(ctx, sessionID, lastEvent)
}

func (r *redialer) withBackoff(
	ctx context.Context,
	sessionID string,
	lastEvent string,
) *apiwire.Wire {
	for attempt := 1; attempt <= r.policy.Max; attempt++ {
		if err := r.sleep(ctx, time.Duration(attempt)*r.policy.Backoff); err != nil {
			return nil
		}
		conn, err := r.redial(ctx, sessionID, lastEvent)
		if ctx.Err() != nil {
			return nil
		}
		if err == nil {
			return conn
		}
		slog.WarnContext(ctx, "apidriver: redial failed",
			"provider", r.spec.ID, "attempt", attempt, "err", err)
	}
	return nil
}

func (r *redialer) sleep(
	ctx context.Context,
	d time.Duration,
) error {
	if r.policy.Sleep != nil {
		return r.policy.Sleep(ctx, d)
	}
	wait, cancel := context.WithTimeout(ctx, d)
	defer cancel()
	<-wait.Done()
	return ctx.Err()
}

func (r *redialer) redial(
	ctx context.Context,
	sessionID string,
	lastEvent string,
) (
	*apiwire.Wire,
	error,
) {
	transport, err := r.dial(ctx)
	if err != nil {
		return nil, fmt.Errorf("dial: %w", err)
	}
	conn := apiwire.NewJSONRPCWire(jsonrpcconn.NewTransport(transport))
	if err := Handshake(ctx, r.spec, conn); err != nil {
		return nil, errors.Join(err, conn.Close())
	}
	if !r.link.Swap(ctx, conn) {
		return nil, errors.Join(errClosed, conn.Close())
	}
	if sessionID == "" {
		return conn, nil
	}
	if err := r.resume(ctx, sessionID, lastEvent); err != nil {
		return nil, errors.Join(err, conn.Close())
	}
	return conn, nil
}

func (r *redialer) resume(
	ctx context.Context,
	sessionID string,
	lastEvent string,
) error {
	event := r.spec.Events[lastEvent]
	if len(event.Resume) == 0 {
		return fmt.Errorf("apidriver: %s: event %q declares no resume path", r.spec.ID, lastEvent)
	}
	_, err := r.session.reestablish(ctx, event, nil, sessionID)
	return err
}

func (r *redialer) failure(
	ctx context.Context,
	sessionID string,
) apiframe.Event {
	values := map[string]string{"reason": lostReason, apistate.SessionKey: sessionID}
	doc := r.failureDocument(values)
	if len(doc) == 0 {
		maps.Copy(doc, stringsAsAny(values))
	}
	raw, err := json.Marshal(doc)
	if err != nil {
		slog.WarnContext(ctx, "apidriver: encode failure event", "provider", r.spec.ID, "err", err)
	}
	return apiframe.Event{Canonical: descriptor.HookTurnFailed, Raw: raw}
}

func (r *redialer) failureDocument(values map[string]string) (doc map[string]any) {
	doc = map[string]any{}
	api := r.spec.Events[descriptor.HookTurnFailed].API
	if api == nil {
		return doc
	}
	for field, expr := range api.Map {
		setPath(doc, expr.Literal(), values[field])
	}
	return doc
}

func stringsAsAny(values map[string]string) (out map[string]any) {
	out = make(map[string]any, len(values))
	for key, value := range values {
		out[key] = value
	}
	return out
}

func setPath(
	doc map[string]any,
	path string,
	value string,
) {
	unset := path == "" || value == ""
	if unset || strings.ContainsAny(path, pathBarred) {
		return
	}
	keys := strings.Split(path, pathDivider)
	for _, key := range keys[:len(keys)-1] {
		next, ok := doc[key].(map[string]any)
		if !ok {
			next = map[string]any{}
			doc[key] = next
		}
		doc = next
	}
	doc[keys[len(keys)-1]] = value
}
