package apiclient

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiframe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiwire"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/jsonrpcwire"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

func (drv *ApidriverDriver) translateLoop(
	ctx context.Context,
	conn *apiwire.ApidriverWire,
) {
	defer close(drv.out)
	for conn != nil {
		drv.pump(ctx, conn)
		conn = drv.reconnectAfterDrop(ctx, conn)
	}
}

func (drv *ApidriverDriver) pump(
	ctx context.Context,
	conn *apiwire.ApidriverWire,
) {
	for frame := range conn.Frames() {
		drv.translate(ctx, conn, frame)
	}
}

func (drv *ApidriverDriver) translate(
	ctx context.Context,
	conn apiwire.ApidriverReplier,
	frame jsonrpcwire.JSONRPCFrame,
) {
	var params map[string]any
	if err := json.Unmarshal(frame.Params, &params); err != nil {
		return
	}
	drv.remember(frame.Method, params)
	primary, ok := apiframe.ResolveDispatch(drv.spec, frame.Method, params)
	if !ok {
		drv.refuseUnmapped(ctx, conn, frame)
		return
	}
	for _, canonical := range drv.canonicals(frame, params, primary) {
		drv.deliver(ctx, frame, params, canonical)
	}
}

func (drv *ApidriverDriver) canonicals(
	frame jsonrpcwire.JSONRPCFrame,
	params map[string]any,
	primary string,
) []string {
	if frame.ID != nil {
		return []string{primary}
	}
	return slices.Concat([]string{primary}, apiframe.DispatchRiders(drv.spec, frame.Method, params))
}

func (drv *ApidriverDriver) deliver(
	ctx context.Context,
	frame jsonrpcwire.JSONRPCFrame,
	params map[string]any,
	canonical string,
) {
	if canonical == descriptor.HookTurnStop || canonical == descriptor.HookTurnFailed {
		drv.clearInflight()
	}
	askID := frame.ID
	if askID == nil {
		askID = drv.httpAskID(canonical, params)
	}
	drv.emit(ctx, apiframe.ApidriverEvent{
		Canonical: canonical,
		Raw:       drv.overlaid(frame, params, canonical),
		AskID:     askID,
	})
}

func (drv *ApidriverDriver) overlaid(
	frame jsonrpcwire.JSONRPCFrame,
	params map[string]any,
	canonical string,
) json.RawMessage {
	overlay := drv.overlay(canonical, frame.Method)
	if len(overlay) == 0 {
		return frame.Params
	}
	merged, err := apidriverWithOverlay(params, overlay)
	if err != nil {
		return frame.Params
	}
	return merged
}

func (drv *ApidriverDriver) overlay(
	canonical string,
	wireMethod string,
) map[string]any {
	overlay := drv.capturedValues()
	byWire := apidriverByWire(drv.spec, canonical, wireMethod)
	if len(byWire) == 0 {
		return overlay
	}
	if overlay == nil {
		overlay = make(map[string]any, len(byWire))
	}
	for key, value := range byWire {
		overlay[key] = value
	}
	return overlay
}

func apidriverByWire(
	d *descriptor.Descriptor,
	canonical string,
	wireMethod string,
) map[string]string {
	event, ok := d.Events[canonical]
	if !ok || event.API == nil {
		return nil
	}
	return event.API.ByWire[wireMethod]
}

func apidriverWithOverlay(
	decoded map[string]any,
	overlay map[string]any,
) (
	json.RawMessage,
	error,
) {
	merged := make(map[string]any, len(decoded)+len(overlay))
	maps.Copy(merged, decoded)
	maps.Copy(merged, overlay)
	return json.Marshal(merged)
}

func (drv *ApidriverDriver) Dispatch(
	ctx context.Context,
	canonical string,
	values map[string]string,
) (
	map[string]string,
	error,
) {
	out, err := drv.EstablishSession(ctx, canonical, values)
	if err != nil {
		return nil, err
	}
	event := drv.spec.Events[canonical]
	drv.holdTurn(event.Action)
	led, lead := drv.leadValues(values)
	if lead != "" {
		out["text"] = led["text"]
	}
	err = drv.runSteps(ctx, event.Action, out)
	if err == nil {
		drv.spendLead(lead)
		return out, nil
	}
	drv.clearInflight()
	if !drv.sessionLost(err) {
		return nil, err
	}
	slog.WarnContext(ctx, "apidriver: session is gone under an established connection; recovering",
		"provider", drv.spec.ID, "event", canonical, "lost_session_id", out[apidriverSessionKey], "err", err)
	return drv.redeliver(ctx, event, led, lead, out[apidriverSessionKey], err)
}

func (drv *ApidriverDriver) redeliver(
	ctx context.Context,
	event descriptor.EventSpec,
	values map[string]string,
	lead string,
	lostSessionID string,
	cause error,
) (
	map[string]string,
	error,
) {
	recovered, err := drv.recoverLostSession(ctx, event, values, lostSessionID)
	if err != nil {
		return nil, fmt.Errorf("%w (after %w)", err, cause)
	}
	drv.holdTurn(event.Action)
	drv.spendLead(lead)
	return recovered, nil
}

func (drv *ApidriverDriver) InjectAt(
	ctx context.Context,
	at string,
	values map[string]string,
) error {
	step := drv.injectAt(at)
	if step == nil {
		return nil
	}
	if step.PromptLead != "" {
		drv.armLead(values)
		return nil
	}
	if step.Call == "" {
		return nil
	}
	merged, literals := drv.injectValues(values)
	payload, _ := mapping.ExpandTree(step.Send, merged, literals).(map[string]any)
	if _, err := drv.current().Call(ctx, step.Call, payload); err != nil {
		return fmt.Errorf("apidriver: %s: %s: %w", drv.spec.ID, step.Call, err)
	}
	return nil
}

func (drv *ApidriverDriver) injectValues(values map[string]string) (
	merged map[string]string,
	literals mapping.OutboundLiterals,
) {
	drv.mu.Lock()
	defer drv.mu.Unlock()
	merged = apidriverCloneValues(drv.remembered)
	merged[apidriverCallIDKey] = newApidriverCallID()
	literals = maps.Clone(drv.literals)
	maps.Copy(merged, values)
	return merged, literals
}

func (drv *ApidriverDriver) holdTurn(action []descriptor.CallStep) {
	drv.mu.Lock()
	defer drv.mu.Unlock()
	drv.inflight = len(action) > 0
}

func (drv *ApidriverDriver) clearInflight() {
	drv.mu.Lock()
	defer drv.mu.Unlock()
	drv.inflight = false
}
