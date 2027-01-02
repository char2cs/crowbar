package typed

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed/internal/composer"
)

type message struct {
	descriptor   *mapping.AliasDescriptor
	dispatch     string
	lead         string
	needsRestart bool
}

func (m message) whileIdle(
	st ledger.State,
) (
	words string,
	err error,
) {
	alone, noted := composer.CanType(m.descriptor, m.dispatch), composer.CanType(m.descriptor, m.note(st)+m.dispatch)
	plain := alone && noted
	if m.needsRestart || !plain {
		return "", submission.ErrNotTypeable
	}
	return m.dispatch, nil
}

func (m message) whileWorking(
	st ledger.State,
) (
	words string,
	err error,
) {
	literal, ok := composer.Literal(m.descriptor, m.dispatch)
	buried := m.note(st) != "" && !composer.CanType(m.descriptor, m.dispatch)
	asked := len(st.OpenAsks()) > 0
	refused := buried || asked
	if !ok || refused {
		return "", submission.ErrNotTypeable
	}
	return literal, nil
}

func (m message) note(
	st ledger.State,
) string {
	return st.MoveNote() + m.lead
}
