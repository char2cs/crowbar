package integration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/port"
)

const (
	pending result = iota
	succeeded
	failed
)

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

type result int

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

func (o *operationRecord) Reason() string {
	return o.reason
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

func (w *World) Start(
	variety string,
	label string,
	folder string,
) (
	operation port.Operation,
	err error,
) {
	if err = w.faults["start"]; err != nil {
		return nil, err
	}
	w.started++
	w.operation = &operationRecord{kind: variety, label: label, folder: folder, world: w}
	return w.operation, nil
}

func (w *World) Started() int {
	return w.started
}

func (w *World) Operation() *operationRecord {
	return w.operation
}
