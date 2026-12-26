package apistate

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/apiframe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiclient/apistate/frame"
)

func (m *remembering) Established(values map[string]string) (
	out map[string]string,
	already bool,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.established {
		return nil, false
	}
	out = frame.CloneValues(values)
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

func (m *remembering) RecordBirth(values map[string]string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.birth == nil {
		m.birth = frame.CloneValues(values)
	}
}

func (m *remembering) MarkEstablished(sessionID string) {
	if sessionID == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.established = true
	m.remembered[SessionKey] = sessionID
}

func (m *remembering) Reopen(values map[string]string) (out map[string]string) {
	m.mu.Lock()
	out = frame.CloneValues(m.birth)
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
