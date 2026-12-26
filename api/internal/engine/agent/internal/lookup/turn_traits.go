package lookup

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/prompt"
)

type turnTraits struct {
	descriptor *descriptor.Descriptor
	answers    mapping.AnswerRenderer
	routing    mapping.OutboundRouting
}

func NewTurnTraits(
	d *descriptor.Descriptor,
	answers mapping.AnswerRenderer,
	routing mapping.OutboundRouting,
) prompt.Turn {
	return turnTraits{descriptor: d, answers: answers, routing: routing}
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
