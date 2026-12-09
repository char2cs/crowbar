package protocol

import (
	"context"
	"encoding/json"
	"maps"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func (drv *ApidriverDriver) translateLoop(
	ctx context.Context,
	conn *apidriverWire,
) {
	defer close(drv.out)
	for conn != nil {
		drv.pump(ctx, conn)
		conn = drv.reconnectAfterDrop(ctx, conn)
	}
}

func (drv *ApidriverDriver) pump(
	ctx context.Context,
	conn *apidriverWire,
) {
	for frame := range conn.Frames() {
		drv.translate(ctx, conn, frame)
	}
}

func (drv *ApidriverDriver) translate(
	ctx context.Context,
	conn apidriverReplier,
	frame JSONRPCFrame,
) {
	var params map[string]any
	if err := json.Unmarshal(frame.Params, &params); err != nil {
		return
	}
	drv.remember(frame.Method, params)
	primary, ok := ResolveDispatch(drv.spec, frame.Method, params)
	if !ok {
		drv.refuseUnmapped(ctx, conn, frame)
		return
	}
	for _, canonical := range drv.canonicals(frame, params, primary) {
		drv.deliver(ctx, frame, params, canonical)
	}
}

func (drv *ApidriverDriver) canonicals(
	frame JSONRPCFrame,
	params map[string]any,
	primary string,
) []string {
	if frame.ID != nil {
		return []string{primary}
	}
	return slices.Concat([]string{primary}, DispatchRiders(drv.spec, frame.Method, params))
}

func (drv *ApidriverDriver) deliver(
	ctx context.Context,
	frame JSONRPCFrame,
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
	drv.emit(ctx, ApidriverEvent{
		Canonical: canonical,
		Raw:       drv.overlaid(frame, params, canonical),
		AskID:     askID,
	})
}

func (drv *ApidriverDriver) overlaid(
	frame JSONRPCFrame,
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
