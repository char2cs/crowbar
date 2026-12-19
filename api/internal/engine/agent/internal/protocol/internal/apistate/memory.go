package apistate

import (
	"maps"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiframe"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const SessionKey = "session_id"

type Memory struct {
	mu          sync.Mutex
	established bool
	birth       map[string]string
	remembered  map[string]string
	literals    mapping.OutboundLiterals
	frameValues map[string]apiframe.FrameValue
}

func NewMemory() *Memory {
	return &Memory{
		remembered:  map[string]string{},
		literals:    mapping.OutboundLiterals{},
		frameValues: map[string]apiframe.FrameValue{},
	}
}

func (m *Memory) SessionID() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.remembered[SessionKey]
}

func (m *Memory) Outbound(values map[string]string) (
	merged map[string]string,
	literals mapping.OutboundLiterals,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	merged = CloneValues(m.remembered)
	merged[CallIDKey] = NewCallID()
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

func (m *Memory) Inject(values map[string]string) (
	merged map[string]string,
	literals mapping.OutboundLiterals,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	merged = CloneValues(m.remembered)
	merged[CallIDKey] = NewCallID()
	literals = maps.Clone(m.literals)
	maps.Copy(merged, values)
	return merged, literals
}

func (m *Memory) Literals() mapping.OutboundLiterals {
	m.mu.Lock()
	defer m.mu.Unlock()
	return maps.Clone(m.literals)
}

func (m *Memory) StoreFrame(
	name string,
	value apiframe.FrameValue,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.frameValues[name] = value
}

func (m *Memory) Captured() map[string]any {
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
