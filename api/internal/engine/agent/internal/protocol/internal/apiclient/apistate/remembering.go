package apistate

import (
	"maps"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/apiframe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient/apistate/frame"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient/apistate/hold"
)

type remembering struct {
	mu          sync.Mutex
	established bool
	birth       map[string]string
	remembered  map[string]string
	literals    mapping.OutboundLiterals
	frameValues map[string]apiframe.FrameValue
}

func NewMemory() Memory {
	r := &remembering{
		remembered:  map[string]string{},
		literals:    mapping.OutboundLiterals{},
		frameValues: map[string]apiframe.FrameValue{},
	}
	return Memory{Identity: r, Birth: r, Merger: r, Capture: r, Keeper: r}
}

func (m *remembering) SessionID() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.remembered[SessionKey]
}

func (m *remembering) Outbound(values map[string]string) (
	merged map[string]string,
	literals mapping.OutboundLiterals,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	merged = frame.CloneValues(m.remembered)
	merged[frame.CallIDKey] = frame.NewCallID()
	literals = maps.Clone(m.literals)
	for name, value := range m.frameValues {
		key := descriptor.CapturedNamespace + "." + name
		merged[key] = value.Text
		if value.Literal {
			literals[key] = struct{}{}
		}
	}
	for key, value := range values {
		merged[key] = value
		delete(literals, key)
	}
	return merged, literals
}

func (m *remembering) Inject(values map[string]string) (
	merged map[string]string,
	literals mapping.OutboundLiterals,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	merged = frame.CloneValues(m.remembered)
	merged[frame.CallIDKey] = frame.NewCallID()
	literals = maps.Clone(m.literals)
	maps.Copy(merged, values)
	return merged, literals
}

func (m *remembering) Literals() mapping.OutboundLiterals {
	m.mu.Lock()
	defer m.mu.Unlock()
	return maps.Clone(m.literals)
}

func (m *remembering) StoreFrame(
	name string,
	value apiframe.FrameValue,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.frameValues[name] = value
}

func (m *remembering) Captured() map[string]any {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.frameValues) == 0 {
		return nil
	}
	texts := make(map[string]string, len(m.frameValues))
	for name, value := range m.frameValues {
		texts[name] = value.Text
	}
	return map[string]any{descriptor.CapturedNamespace: texts}
}

func (m *remembering) Store(
	field string,
	text string,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.remembered[field] = text
}

func (m *remembering) StoreLiteral(
	field string,
	text string,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.remembered[field] = text
	m.literals[field] = struct{}{}
}

func (m *remembering) Restore(
	field string,
	prior apiframe.HeldValue,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	hold.Restore(m.remembered, m.literals, field, prior)
}

func (m *remembering) Withdraw(capture map[string]string) map[string]apiframe.HeldValue {
	m.mu.Lock()
	defer m.mu.Unlock()
	return hold.Withdraw(m.remembered, m.literals, capture)
}
