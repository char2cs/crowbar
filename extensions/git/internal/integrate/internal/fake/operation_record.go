package fake

type operationRecord struct {
	kind   string
	label  string
	folder string
	state  string
	note   string
	reason string
	result result
	world  *World
}

func (o *operationRecord) Kind() string {
	return o.kind
}

func (o *operationRecord) Folder() string {
	return o.folder
}

func (o *operationRecord) State() string {
	return o.state
}

func (o *operationRecord) Note() string {
	return o.note
}

func (o *operationRecord) Failed() bool {
	return o.result == failed
}

func (o *operationRecord) Succeeded() bool {
	return o.result == succeeded
}

func (o *operationRecord) SaveState(state string) {
	o.state = state
}

func (o *operationRecord) Succeed(note string) error {
	o.result = succeeded
	o.note = note
	return o.world.faults["succeed"]
}

func (o *operationRecord) Fail(reason string) error {
	o.result = failed
	o.reason = reason
	return nil
}
