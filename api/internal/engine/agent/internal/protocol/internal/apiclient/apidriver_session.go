package apiclient

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiframe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/jsonrpcwire"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

const apidriverSessionKey = "session_id"

var ErrApidriverSessionLost = errors.New("apidriver: the provider no longer has the session")

func (drv *ApidriverDriver) EstablishSession(
	ctx context.Context,
	canonical string,
	values map[string]string,
) (
	map[string]string,
	error,
) {
	event, declared := drv.spec.Events[canonical]
	if !declared {
		return nil, fmt.Errorf("apidriver: %s does not declare event %q", drv.spec.ID, canonical)
	}
	if out, already := drv.alreadyEstablished(values); already {
		return out, nil
	}
	drv.recordBirth(canonical, values)
	return drv.enterSession(ctx, event, values)
}

func (drv *ApidriverDriver) alreadyEstablished(values map[string]string) (
	out map[string]string,
	already bool,
) {
	drv.mu.Lock()
	defer drv.mu.Unlock()
	if !drv.established {
		return nil, false
	}
	out = apidriverCloneValues(values)
	for key, value := range out {
		if remembered, ok := drv.remembered[key]; ok && value == "" {
			out[key] = remembered
		}
	}
	if id := drv.remembered[apidriverSessionKey]; id != "" {
		out[apidriverSessionKey] = id
	}
	return out, true
}

func (drv *ApidriverDriver) recordBirth(
	canonical string,
	values map[string]string,
) {
	drv.mu.Lock()
	defer drv.mu.Unlock()
	if drv.birth == nil {
		drv.birth = apidriverCloneValues(values)
	}
	drv.lastEvent = canonical
}

func (drv *ApidriverDriver) enterSession(
	ctx context.Context,
	event descriptor.EventSpec,
	values map[string]string,
) (
	map[string]string,
	error,
) {
	out := apidriverCloneValues(values)
	resuming := out[apidriverSessionKey] != ""
	steps := event.Fresh
	if resuming {
		steps = event.Resume
	}
	settle := drv.originate()
	if err := drv.runSteps(ctx, steps, out); err != nil {
		settle("")
		if resuming {
			return nil, drv.lostSessionError(err, out[apidriverSessionKey])
		}
		return nil, err
	}
	drv.markEstablished(out)
	settle(out[apidriverSessionKey])
	if !resuming {
		drv.armLead(out)
	}
	return out, nil
}

func (drv *ApidriverDriver) lostSessionError(
	err error,
	sessionID string,
) error {
	if drv.sessionLost(err) {
		return fmt.Errorf("%w: %s: %w", ErrApidriverSessionLost, sessionID, err)
	}
	return err
}

func (drv *ApidriverDriver) markEstablished(out map[string]string) {
	if out[apidriverSessionKey] == "" {
		return
	}
	drv.mu.Lock()
	defer drv.mu.Unlock()
	drv.established = true
	drv.remembered[apidriverSessionKey] = out[apidriverSessionKey]
}

func (drv *ApidriverDriver) sessionLost(err error) bool {
	var callErr *jsonrpcwire.JSONRPCCallError
	refused := drv.spec.Session.Refused
	if refused == nil || refused.RPCCode == 0 {
		return false
	}
	if !errors.As(err, &callErr) || callErr.Code != refused.RPCCode {
		return false
	}
	return slices.ContainsFunc(refused.Needles, func(needle string) bool {
		return needle != "" && strings.Contains(callErr.Message, needle)
	})
}

func (drv *ApidriverDriver) reopen(values map[string]string) (out map[string]string) {
	drv.mu.Lock()
	out = apidriverCloneValues(drv.birth)
	drv.established = false
	drv.remembered = map[string]string{}
	drv.literals = map[string]struct{}{}
	drv.frameValues = map[string]apiframe.ApidriverFrameValue{}
	drv.mu.Unlock()
	for key, value := range values {
		out[key] = value
	}
	return out
}

func (drv *ApidriverDriver) reestablish(
	ctx context.Context,
	event descriptor.EventSpec,
	values map[string]string,
	sessionID string,
) (
	map[string]string,
	error,
) {
	settle := drv.originate()
	out := drv.reopen(values)
	out[apidriverSessionKey] = sessionID
	if err := drv.runSteps(ctx, event.Resume, out); err != nil {
		settle("")
		return nil, fmt.Errorf("apidriver: %s: re-enter session: %w", drv.spec.ID, err)
	}
	drv.markEstablished(out)
	settle(out[apidriverSessionKey])
	return out, nil
}

func (drv *ApidriverDriver) recoverLostSession(
	ctx context.Context,
	event descriptor.EventSpec,
	values map[string]string,
	lostSessionID string,
) (
	map[string]string,
	error,
) {
	if lostSessionID == "" || len(event.Resume) == 0 {
		return nil, fmt.Errorf("%w: %s: no declared resume path", ErrApidriverSessionLost, lostSessionID)
	}
	out, err := drv.reestablish(ctx, event, values, lostSessionID)
	if err != nil {
		return nil, drv.lostSessionError(err, lostSessionID)
	}
	return out, drv.runSteps(ctx, event.Action, out)
}

const (
	apidriverContextMoment = "context"
	apidriverLeadSeparator = "\n\n"
	apidriverTextKey       = "text"
)

func (drv *ApidriverDriver) injectAt(at string) *descriptor.InjectSpec {
	for index := range drv.spec.Inject {
		if drv.spec.Inject[index].At == at {
			return &drv.spec.Inject[index]
		}
	}
	return nil
}

func (drv *ApidriverDriver) armLead(values map[string]string) {
	step := drv.injectAt(apidriverContextMoment)
	if step == nil || step.PromptLead == "" {
		return
	}
	lead := mapping.Substitute(step.PromptLead, values)
	if strings.TrimSpace(lead) == "" {
		return
	}
	drv.mu.Lock()
	defer drv.mu.Unlock()
	drv.lead = lead
}

func (drv *ApidriverDriver) leadValues(values map[string]string) (
	led map[string]string,
	lead string,
) {
	drv.mu.Lock()
	lead = drv.lead
	drv.mu.Unlock()
	if lead == "" || values[apidriverTextKey] == "" {
		return values, ""
	}
	led = maps.Clone(values)
	led[apidriverTextKey] = lead + apidriverLeadSeparator + values[apidriverTextKey]
	return led, lead
}

func (drv *ApidriverDriver) spendLead(lead string) {
	if lead == "" {
		return
	}
	drv.mu.Lock()
	defer drv.mu.Unlock()
	if drv.lead == lead {
		drv.lead = ""
	}
}
