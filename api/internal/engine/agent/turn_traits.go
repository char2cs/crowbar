package agent

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

type turnTraits struct {
	descriptor *descriptor.Descriptor
	answers    mapping.AnswerRenderer
	routing    mapping.OutboundRouting
}

func (t turnTraits) SessionPersists() string {
	return t.descriptor.Session.Persists
}

func (t turnTraits) AnswerEndsAtAction() bool {
	return t.answers.EndsAtAction()
}

func (t turnTraits) OpensTurn(
	kind string,
) bool {
	return t.routing.OpensTurn(kind)
}
