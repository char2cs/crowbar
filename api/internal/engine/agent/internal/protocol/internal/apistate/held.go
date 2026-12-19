package apistate

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiframe"
)

func (m *Memory) Store(
	field string,
	text string,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.remembered[field] = text
}

func (m *Memory) StoreLiteral(
	field string,
	text string,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.remembered[field] = text
	m.literals[field] = struct{}{}
}

func (m *Memory) Restore(
	field string,
	prior apiframe.HeldValue,
) {
	if !prior.Held {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.remembered[field] = prior.Value
	if prior.Literal {
		m.literals[field] = struct{}{}
		return
	}
	delete(m.literals, field)
}

func (m *Memory) Withdraw(capture map[string]string) (prior map[string]apiframe.HeldValue) {
	if len(capture) == 0 {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	prior = make(map[string]apiframe.HeldValue, len(capture))
	for field := range capture {
		value, held := m.remembered[field]
		_, literal := m.literals[field]
		prior[field] = apiframe.HeldValue{Value: value, Literal: literal, Held: held}
		delete(m.remembered, field)
		delete(m.literals, field)
	}
	return prior
}
