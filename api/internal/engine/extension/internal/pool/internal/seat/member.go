package seat

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/instance"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool/internal/model"
)

type Member struct {
	Lane     model.Lane
	Kind     string
	Instance instance.Instance
	Busy     bool
	Parked   chan struct{}
}

func (m *Member) Claim() {
	if m.Parked != nil {
		close(m.Parked)
		m.Parked = nil
	}
	m.Busy = true
}

func (m *Member) Grant(
	kind string,
) {
	m.Claim()
	m.Kind = kind
}
