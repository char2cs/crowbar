package fake

type operationRecord struct {
	Kind      string
	Label     string
	Folder    string
	State     string
	Note      string
	reason    string
	Succeeded bool
	Failed    bool
	world     *World
}

func (o *operationRecord) SaveState(state string) {
	o.State = state
}

func (o *operationRecord) Succeed(note string) error {
	o.Succeeded = true
	o.Note = note
	return o.world.Faults["succeed"]
}

func (o *operationRecord) Fail(reason string) error {
	o.Failed = true
	o.reason = reason
	return nil
}
