package thread

type RecordSetSelection struct {
	ThreadID string
	Model    string
	Effort   string
}

func (c RecordSetSelection) AggregateID() string  { return c.ThreadID }
func (c RecordSetSelection) EventName() string    { return eventPrefix + "selection_set." + c.ThreadID }
func (c RecordSetSelection) ShouldSnapshot() bool { return false }

func (c RecordSetSelection) Validate(
	current *Record,
) error {
	return requireRecord(current, "set selection")
}

func (c RecordSetSelection) EmitEvent(
	current *Record,
) Record {
	next := *current
	next.Model = c.Model
	next.Effort = c.Effort
	return next
}
