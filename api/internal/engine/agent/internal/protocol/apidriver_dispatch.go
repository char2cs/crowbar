package protocol

import (
	"context"
	"fmt"
	"log/slog"
	"maps"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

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
