package spec

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/event"
)

func (d *Descriptor) AnswerFor(canonical string) (
	event.AnswerEventSpec,
	bool,
) {
	eventSpec, ok := d.Events[canonical]
	if !ok || !eventSpec.AcceptsAnswer() {
		return event.AnswerEventSpec{}, false
	}
	return event.AnswerEventSpec{
		TimeoutSeconds: eventSpec.TimeoutSeconds,
		AnswersInto:    eventSpec.AnswersInto,
		Responses:      eventSpec.Reply,
	}, true
}
