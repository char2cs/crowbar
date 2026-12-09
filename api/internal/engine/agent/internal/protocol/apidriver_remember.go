package protocol

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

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
			drv.storeFrameValue(name, apidriverFrameValue{text: text, literal: literal})
		}
	}
}

func (drv *ApidriverDriver) storeFrameValue(
	name string,
	value apidriverFrameValue,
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
		texts[name] = value.text
	}
	return map[string]any{descriptor.CapturedNamespace: texts}
}

func (drv *ApidriverDriver) addFrameValues(
	values map[string]string,
	literals mapping.OutboundLiterals,
) {
	for name, value := range drv.frameValues {
		key := descriptor.CapturedNamespace + "." + name
		values[key] = value.text
		if value.literal {
			literals[key] = struct{}{}
		}
	}
}
