package edit

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"

type SetSelection struct {
	ThreadID string
	Model    string
	Effort   string
}

func (c SetSelection) AggregateID() string  { return c.ThreadID }
func (c SetSelection) EventName() string    { return record.EventPrefix + "selection_set." + c.ThreadID }
func (c SetSelection) ShouldSnapshot() bool { return false }

func (c SetSelection) Validate(
	current *record.Record,
) error {
	return record.RequireRecord(current, "set selection")
}

func (c SetSelection) EmitEvent(
	current *record.Record,
) record.Record {
	next := *current
	next.Model = c.Model
	next.Effort = c.Effort
	return next
}
