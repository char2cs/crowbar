package apiclient

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiframe"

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
	prior apiframe.ApidriverHeldValue,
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
	prior apiframe.ApidriverHeldValue,
) {
	if !prior.Held {
		return
	}
	drv.mu.Lock()
	defer drv.mu.Unlock()
	drv.remembered[field] = prior.Value
	if prior.Literal {
		drv.literals[field] = struct{}{}
		return
	}
	delete(drv.literals, field)
}

func (drv *ApidriverDriver) withdraw(capture map[string]string) (prior map[string]apiframe.ApidriverHeldValue) {
	if len(capture) == 0 {
		return nil
	}
	drv.mu.Lock()
	defer drv.mu.Unlock()
	prior = make(map[string]apiframe.ApidriverHeldValue, len(capture))
	for field := range capture {
		value, held := drv.remembered[field]
		_, literal := drv.literals[field]
		prior[field] = apiframe.ApidriverHeldValue{Value: value, Literal: literal, Held: held}
		delete(drv.remembered, field)
		delete(drv.literals, field)
	}
	return prior
}

func (drv *ApidriverDriver) remember(
	method string,
	params map[string]any,
) {
	for _, entry := range drv.spec.Runtime.API.Remember {
		if !entry.In.Has(method) || !mapping.Match(params, entry.When) {
			continue
		}
		drv.rememberFields(entry.Capture, params)
	}
}

func (drv *ApidriverDriver) rememberFields(
	capture map[string]string,
	params map[string]any,
) {
	for name, path := range capture {
		text, literal, ok := mapping.Captured(params, descriptor.Paths(path))
		if ok {
			drv.storeFrameValue(name, apiframe.ApidriverFrameValue{Text: text, Literal: literal})
		}
	}
}

func (drv *ApidriverDriver) storeFrameValue(
	name string,
	value apiframe.ApidriverFrameValue,
) {
	drv.mu.Lock()
	defer drv.mu.Unlock()
	drv.frameValues[name] = value
}

func (drv *ApidriverDriver) capturedValues() map[string]any {
	drv.mu.Lock()
	defer drv.mu.Unlock()
	if len(drv.frameValues) == 0 {
		return nil
	}
	texts := make(map[string]string, len(drv.frameValues))
	for name, value := range drv.frameValues {
		texts[name] = value.Text
	}
	return map[string]any{descriptor.CapturedNamespace: texts}
}

func (drv *ApidriverDriver) addFrameValues(
	values map[string]string,
	literals mapping.OutboundLiterals,
) {
	for name, value := range drv.frameValues {
		key := descriptor.CapturedNamespace + "." + name
		values[key] = value.Text
		if value.Literal {
			literals[key] = struct{}{}
		}
	}
}
