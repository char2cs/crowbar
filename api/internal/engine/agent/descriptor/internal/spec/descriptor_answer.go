package spec

func (d *Descriptor) AnswerFor(canonical string) (
	AnswerEventSpec,
	bool,
) {
	event, ok := d.Events[canonical]
	if !ok || !event.answerable() {
		return AnswerEventSpec{}, false
	}
	return AnswerEventSpec{
		TimeoutSeconds: event.TimeoutSeconds,
		AnswersInto:    event.AnswersInto,
		Responses:      event.Reply,
	}, true
}

func (e EventSpec) answerable() bool {
	if _, direction := e.AnyWireEvent(); direction != directionAsk {
		return false
	}
	if e.Answerable != nil && !*e.Answerable {
		return false
	}
	return len(e.Reply) > 0
}
