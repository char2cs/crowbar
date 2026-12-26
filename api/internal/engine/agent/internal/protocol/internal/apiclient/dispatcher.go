package apiclient

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/apiframe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/apiwire"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/jsonrpcwire"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient/apistate"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient/turnstate"
)

const (
	askIDField     = "ask_id"
	methodNotFound = -32601
)

type dispatcher struct {
	spec    *descriptor.Descriptor
	out     chan apiframe.Event
	mem     apistate.Memory
	turn    turnstate.Turn
	link    *link
	session *session
	steps   *stepper
	redial  *redialer
}

func (d *dispatcher) loop(
	ctx context.Context,
	conn *apiwire.Wire,
) {
	defer close(d.out)
	for conn != nil {
		d.pump(ctx, conn)
		conn = d.redial.afterDrop(ctx, conn)
	}
}

func (d *dispatcher) pump(
	ctx context.Context,
	conn *apiwire.Wire,
) {
	for frame := range conn.Frames() {
		d.translate(ctx, conn, frame)
	}
}

func (d *dispatcher) translate(
	ctx context.Context,
	conn apiwire.Replier,
	frame jsonrpcwire.Frame,
) {
	var params map[string]any
	if err := json.Unmarshal(frame.Params, &params); err != nil {
		return
	}
	d.remember(frame.Method, params)
	primary, ok := ResolveDispatch(d.spec, frame.Method, params)
	if !ok {
		d.refuseUnmapped(ctx, conn, frame)
		return
	}
	for _, canonical := range d.canonicals(frame, params, primary) {
		d.deliver(ctx, frame, params, canonical)
	}
}

func (d *dispatcher) remember(
	method string,
	params map[string]any,
) {
	for _, entry := range d.spec.Runtime.API.Remember {
		if !entry.In.Has(method) || !mapping.Match(params, entry.When) {
			continue
		}
		d.rememberFields(entry.Capture, params)
	}
}

func (d *dispatcher) rememberFields(
	capture map[string]string,
	params map[string]any,
) {
	for name, path := range capture {
		text, literal, ok := mapping.Captured(params, descriptor.Paths(path))
		if ok {
			d.mem.StoreFrame(name, apiframe.FrameValue{Text: text, Literal: literal})
		}
	}
}

func (d *dispatcher) refuseUnmapped(
	ctx context.Context,
	conn apiwire.Replier,
	frame jsonrpcwire.Frame,
) {
	if frame.ID == nil {
		return
	}
	if err := conn.ReplyError(frame.ID, methodNotFound, "method not found: "+frame.Method); err != nil {
		slog.DebugContext(ctx, "apidriver: refuse unmapped request",
			"provider", d.spec.ID, "method", frame.Method, "err", err)
	}
}

func (d *dispatcher) canonicals(
	frame jsonrpcwire.Frame,
	params map[string]any,
	primary string,
) []string {
	if frame.ID != nil {
		return []string{primary}
	}
	return slices.Concat([]string{primary}, DispatchRiders(d.spec, frame.Method, params))
}

func (d *dispatcher) deliver(
	ctx context.Context,
	frame jsonrpcwire.Frame,
	params map[string]any,
	canonical string,
) {
	if canonical == descriptor.HookTurnStop || canonical == descriptor.HookTurnFailed {
		d.turn.Clear()
	}
	askID := frame.ID
	if askID == nil {
		askID = d.httpAskID(canonical, params)
	}
	emit(ctx, d.out, apiframe.Event{
		Canonical: canonical,
		Raw:       d.overlaid(frame, params, canonical),
		AskID:     askID,
	})
}

func (d *dispatcher) httpAskID(
	canonical string,
	params map[string]any,
) json.RawMessage {
	event := d.spec.Events[canonical]
	if d.spec.Runtime.API.Delivery != descriptor.APIDeliveryHTTP || event.ReplyRequest == "" {
		return nil
	}
	raw, err := json.Marshal(map[string]string{
		"request": event.ReplyRequest,
		"id":      askIdentifier(event, params),
	})
	if err != nil {
		slog.Warn("apidriver: encode ask id", "provider", d.spec.ID, "err", err)
		return nil
	}
	return raw
}

func askIdentifier(
	event descriptor.EventSpec,
	params map[string]any,
) string {
	if event.API == nil {
		return ""
	}
	id, _ := mapping.Scalar(params, event.API.Map[askIDField])
	return id
}

func (d *dispatcher) overlaid(
	frame jsonrpcwire.Frame,
	params map[string]any,
	canonical string,
) json.RawMessage {
	overlay := d.overlay(canonical, frame.Method)
	if len(overlay) == 0 {
		return frame.Params
	}
	merged, err := withOverlay(params, overlay)
	if err != nil {
		return frame.Params
	}
	return merged
}

func (d *dispatcher) overlay(
	canonical string,
	wireMethod string,
) map[string]any {
	overlay := d.mem.Captured()
	byWire := byWireOverlay(d.spec, canonical, wireMethod)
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

func byWireOverlay(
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

func withOverlay(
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

func (d *dispatcher) dispatch(
	ctx context.Context,
	canonical string,
	values map[string]string,
) (
	map[string]string,
	error,
) {
	out, err := d.session.establish(ctx, canonical, values)
	if err != nil {
		return nil, err
	}
	event := d.spec.Events[canonical]
	d.holdTurn(event.Action)
	led, lead := d.session.leadValues(values)
	if lead != "" {
		out[textKey] = led[textKey]
	}
	err = d.steps.run(ctx, event.Action, out)
	if err == nil {
		d.turn.SpendLead(lead)
		return out, nil
	}
	d.turn.Clear()
	if !d.session.lost(err) {
		return nil, err
	}
	slog.WarnContext(ctx, "apidriver: session is gone under an established connection; recovering",
		"provider", d.spec.ID, "event", canonical, "lost_session_id", out[apistate.SessionKey], "err", err)
	return d.redeliver(ctx, event, led, lead, out[apistate.SessionKey], err)
}

func (d *dispatcher) redeliver(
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
	recovered, err := d.session.recover(ctx, event, values, lostSessionID)
	if err != nil {
		return nil, fmt.Errorf("%w (after %w)", err, cause)
	}
	d.holdTurn(event.Action)
	d.turn.SpendLead(lead)
	return recovered, nil
}

func (d *dispatcher) holdTurn(action []descriptor.CallStep) {
	if len(action) == 0 {
		d.turn.Clear()
		return
	}
	d.turn.Hold()
}

func (d *dispatcher) injectAt(
	ctx context.Context,
	at string,
	values map[string]string,
) error {
	step := d.session.inject(at)
	if step == nil {
		return nil
	}
	if step.PromptLead != "" {
		d.session.armLead(values)
		return nil
	}
	if step.Call == "" {
		return nil
	}
	merged, literals := d.mem.Inject(values)
	payload, _ := mapping.ExpandTree(step.Send, merged, literals).(map[string]any)
	if _, err := d.link.Current().Call(ctx, step.Call, payload); err != nil {
		return fmt.Errorf("apidriver: %s: %s: %w", d.spec.ID, step.Call, err)
	}
	return nil
}

const dispatchOutbound = "out"

func ResolveDispatch(
	d *descriptor.Descriptor,
	wireMethod string,
	params map[string]any,
) (
	canonical string,
	ok bool,
) {
	primary, _ := dispatchMatches(d, wireMethod, params)
	if len(primary) == 0 {
		return "", false
	}
	return primary[0], true
}

func DispatchRiders(
	d *descriptor.Descriptor,
	wireMethod string,
	params map[string]any,
) []string {
	_, riders := dispatchMatches(d, wireMethod, params)
	return riders
}

func dispatchMatches(
	d *descriptor.Descriptor,
	wireMethod string,
	params map[string]any,
) (
	primary []string,
	riders []string,
) {
	for _, name := range slices.Sorted(maps.Keys(d.Events)) {
		event := d.Events[name]
		if !dispatchAccepts(d, name, wireMethod, params) {
			continue
		}
		if event.Also {
			riders = append(riders, name)
			continue
		}
		primary = append(primary, name)
	}
	return primary, riders
}

func dispatchAccepts(
	d *descriptor.Descriptor,
	name string,
	wireMethod string,
	params map[string]any,
) bool {
	event := d.Events[name]
	hooksOnly := !event.HasChannelBlocks() && d.TransportFor(name) == string(descriptor.ChannelHooks)
	if hooksOnly {
		return false
	}
	wire, direction := event.WireEventFor(descriptor.ChannelAPI)
	if direction == dispatchOutbound || !wire.Has(wireMethod) {
		return false
	}
	return mapping.Match(params, event.WhenFor(descriptor.ChannelAPI))
}
