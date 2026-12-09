package protocol

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

func (drv *ApidriverDriver) runSteps(
	ctx context.Context,
	steps []descriptor.CallStep,
	values map[string]string,
) error {
	for _, step := range steps {
		if err := drv.runStep(ctx, step, values); err != nil {
			return err
		}
	}
	return nil
}

func (drv *ApidriverDriver) runStep(
	ctx context.Context,
	step descriptor.CallStep,
	values map[string]string,
) error {
	prior := drv.withdraw(step.Capture)
	result, err := drv.current().Call(ctx, step.Call, drv.stepPayload(step, values))
	if err != nil {
		return fmt.Errorf("apidriver: %s: %s: %w", drv.spec.ID, step.Call, err)
	}
	if len(step.Capture) == 0 {
		return nil
	}
	var decoded map[string]any
	if err := json.Unmarshal(result, &decoded); err != nil {
		return fmt.Errorf("apidriver: %s: %s: parse response: %w", drv.spec.ID, step.Call, err)
	}
	for field, path := range step.Capture {
		drv.captureField(decoded, field, path, values, prior[field])
	}
	return nil
}

func (drv *ApidriverDriver) stepPayload(
	step descriptor.CallStep,
	values map[string]string,
) map[string]any {
	drv.mu.Lock()
	literals := maps.Clone(drv.literals)
	drv.mu.Unlock()
	expand := apidriverCloneValues(values)
	expand[apidriverCallIDKey] = newApidriverCallID()
	payload, _ := mapping.ExpandTree(step.Send, expand, literals).(map[string]any)
	for _, key := range step.Optional {
		if payload[key] == "" {
			delete(payload, key)
		}
	}
	return payload
}

func (drv *ApidriverDriver) captureField(
	decoded map[string]any,
	field string,
	path string,
	values map[string]string,
	prior apidriverHeldValue,
) {
	text, literal, ok := mapping.Captured(decoded, descriptor.Paths(path))
	if !ok {
		drv.restoreHeld(field, prior)
		return
	}
	values[field] = text
	if literal {
		drv.storeLiteral(field, text)
		return
	}
	drv.storeValue(field, text)
}

func (drv *ApidriverDriver) storeValue(
	field string,
	text string,
) {
	drv.mu.Lock()
	defer drv.mu.Unlock()
	drv.remembered[field] = text
}

func (drv *ApidriverDriver) storeLiteral(
	field string,
	text string,
) {
	drv.mu.Lock()
	defer drv.mu.Unlock()
	drv.remembered[field] = text
	drv.literals[field] = struct{}{}
}

func (drv *ApidriverDriver) restoreHeld(
	field string,
	prior apidriverHeldValue,
) {
	if !prior.held {
		return
	}
	drv.mu.Lock()
	defer drv.mu.Unlock()
	drv.remembered[field] = prior.value
	if prior.literal {
		drv.literals[field] = struct{}{}
		return
	}
	delete(drv.literals, field)
}

func (drv *ApidriverDriver) withdraw(capture map[string]string) (prior map[string]apidriverHeldValue) {
	if len(capture) == 0 {
		return nil
	}
	drv.mu.Lock()
	defer drv.mu.Unlock()
	prior = make(map[string]apidriverHeldValue, len(capture))
	for field := range capture {
		value, held := drv.remembered[field]
		_, literal := drv.literals[field]
		prior[field] = apidriverHeldValue{value: value, literal: literal, held: held}
		delete(drv.remembered, field)
		delete(drv.literals, field)
	}
	return prior
}
