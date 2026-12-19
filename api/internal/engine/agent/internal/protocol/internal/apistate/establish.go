package apistate

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiframe"
)

func (m *Memory) Established(values map[string]string) (
	out map[string]string,
	already bool,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.established {
		return nil, false
	}
	out = CloneValues(values)
	for key, value := range out {
		if remembered, ok := m.remembered[key]; ok && value == "" {
			out[key] = remembered
		}
	}
	if id := m.remembered[SessionKey]; id != "" {
		out[SessionKey] = id
	}
	return out, true
}

func (m *Memory) RecordBirth(values map[string]string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.birth == nil {
		m.birth = CloneValues(values)
	}
}

func (m *Memory) MarkEstablished(sessionID string) {
	if sessionID == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.established = true
	m.remembered[SessionKey] = sessionID
}

func (m *Memory) Reopen(values map[string]string) (out map[string]string) {
	m.mu.Lock()
	out = CloneValues(m.birth)
	m.established = false
	m.remembered = map[string]string{}
	m.literals = map[string]struct{}{}
	m.frameValues = map[string]apiframe.FrameValue{}
	m.mu.Unlock()
	for key, value := range values {
		out[key] = value
	}
	return out
}
