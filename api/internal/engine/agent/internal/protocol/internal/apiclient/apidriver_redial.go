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
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiwire"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/jsonrpcconn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/jsonrpcwire"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const (
	apidriverLostReason  = "connection lost before the turn finished"
	apidriverPathBarred  = "[]{}()<>=*|:@#"
	apidriverPathDivider = "."
)

var errApidriverClosed = errors.New("apidriver: driver closed")

func (drv *ApidriverDriver) reconnectAfterDrop(
	ctx context.Context,
	dead *apiwire.ApidriverWire,
) *apiwire.ApidriverWire {
	if drv.dial == nil {
		return nil
	}
	if dead.Overflowed() || ctx.Err() != nil {
		return nil
	}
	if err := dead.Close(); err != nil {
		slog.WarnContext(ctx, "apidriver: close dropped transport", "provider", drv.spec.ID, "err", err)
	}
	sessionID, lastEvent, interrupted := drv.takeInterrupted()
	slog.WarnContext(ctx, "apidriver: transport dropped; redialing",
		"provider", drv.spec.ID, "turn_interrupted", interrupted)
	if interrupted && !drv.emit(ctx, drv.failure(ctx, sessionID)) {
		return nil
	}
	return drv.redialWithBackoff(ctx, sessionID, lastEvent)
}

func (drv *ApidriverDriver) takeInterrupted() (
	sessionID string,
	lastEvent string,
	interrupted bool,
) {
	drv.mu.Lock()
	defer drv.mu.Unlock()
	sessionID, lastEvent, interrupted = drv.remembered[apidriverSessionKey], drv.lastEvent, drv.inflight
	drv.inflight = false
	return sessionID, lastEvent, interrupted
}

func (drv *ApidriverDriver) redialWithBackoff(
	ctx context.Context,
	sessionID string,
	lastEvent string,
) *apiwire.ApidriverWire {
	for attempt := 1; attempt <= drv.policy.Max; attempt++ {
		if err := drv.sleep(ctx, time.Duration(attempt)*drv.policy.Backoff); err != nil {
			return nil
		}
		conn, err := drv.redial(ctx, sessionID, lastEvent)
		if ctx.Err() != nil {
			return nil
		}
		if err == nil {
			return conn
		}
		slog.WarnContext(ctx, "apidriver: redial failed",
			"provider", drv.spec.ID, "attempt", attempt, "err", err)
	}
	return nil
}

func (drv *ApidriverDriver) sleep(
	ctx context.Context,
	d time.Duration,
) error {
	if drv.policy.Sleep != nil {
		return drv.policy.Sleep(ctx, d)
	}
	wait, cancel := context.WithTimeout(ctx, d)
	defer cancel()
	<-wait.Done()
	return ctx.Err()
}

func (drv *ApidriverDriver) redial(
	ctx context.Context,
	sessionID string,
	lastEvent string,
) (
	*apiwire.ApidriverWire,
	error,
) {
	transport, err := drv.dial(ctx)
	if err != nil {
		return nil, fmt.Errorf("dial: %w", err)
	}
	conn := apiwire.NewApidriverJSONRPCWire(jsonrpcconn.NewJSONRPCTransport(transport))
	if err := ApidriverHandshake(ctx, drv.spec, conn); err != nil {
		return nil, errors.Join(err, conn.Close())
	}
	if !drv.swapIn(ctx, conn) {
		return nil, errors.Join(errApidriverClosed, conn.Close())
	}
	if sessionID == "" {
		return conn, nil
	}
	if err := drv.resumeSession(ctx, sessionID, lastEvent); err != nil {
		return nil, errors.Join(err, conn.Close())
	}
	return conn, nil
}

func (drv *ApidriverDriver) swapIn(
	ctx context.Context,
	conn *apiwire.ApidriverWire,
) bool {
	drv.connMu.Lock()
	defer drv.connMu.Unlock()
	if ctx.Err() != nil {
		return false
	}
	drv.conn = conn
	return true
}

func (drv *ApidriverDriver) resumeSession(
	ctx context.Context,
	sessionID string,
	lastEvent string,
) error {
	event := drv.spec.Events[lastEvent]
	if len(event.Resume) == 0 {
		return fmt.Errorf("apidriver: %s: event %q declares no resume path", drv.spec.ID, lastEvent)
	}
	_, err := drv.reestablish(ctx, event, nil, sessionID)
	return err
}

func (drv *ApidriverDriver) emit(
	ctx context.Context,
	event apiframe.ApidriverEvent,
) bool {
	select {
	case drv.out <- event:
		return true
	case <-ctx.Done():
		return false
	}
}

func (drv *ApidriverDriver) failure(
	ctx context.Context,
	sessionID string,
) apiframe.ApidriverEvent {
	values := map[string]string{"reason": apidriverLostReason, apidriverSessionKey: sessionID}
	doc := drv.failureDocument(values)
	if len(doc) == 0 {
		maps.Copy(doc, apidriverStringsAsAny(values))
	}
	raw, err := json.Marshal(doc)
	if err != nil {
		slog.WarnContext(ctx, "apidriver: encode failure event", "provider", drv.spec.ID, "err", err)
	}
	return apiframe.ApidriverEvent{Canonical: descriptor.HookTurnFailed, Raw: raw}
}

func (drv *ApidriverDriver) failureDocument(values map[string]string) (doc map[string]any) {
	doc = map[string]any{}
	api := drv.spec.Events[descriptor.HookTurnFailed].API
	if api == nil {
		return doc
	}
	for field, expr := range api.Map {
		apidriverSetPath(doc, expr.Literal(), values[field])
	}
	return doc
}

func apidriverStringsAsAny(values map[string]string) (out map[string]any) {
	out = make(map[string]any, len(values))
	for key, value := range values {
		out[key] = value
	}
	return out
}

func apidriverSetPath(
	doc map[string]any,
	path string,
	value string,
) {
	unset := path == "" || value == ""
	if unset || strings.ContainsAny(path, apidriverPathBarred) {
		return
	}
	keys := strings.Split(path, apidriverPathDivider)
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

const apidriverMethodNotFound = -32601

func (drv *ApidriverDriver) refuseUnmapped(
	ctx context.Context,
	conn apiwire.ApidriverReplier,
	frame jsonrpcwire.JSONRPCFrame,
) {
	if frame.ID == nil {
		return
	}
	if err := conn.ReplyError(frame.ID, apidriverMethodNotFound, "method not found: "+frame.Method); err != nil {
		slog.DebugContext(ctx, "apidriver: refuse unmapped request",
			"provider", drv.spec.ID, "method", frame.Method, "err", err)
	}
}
