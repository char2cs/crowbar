package fake

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/port"
)

type result int

const (
	pending result = iota
	succeeded
	failed
)

func (w *World) Start(
	kind string,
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
	w.operation = &operationRecord{kind: kind, label: label, folder: folder, world: w}
	return w.operation, nil
}

func (w *World) Started() int {
	return w.started
}

func (w *World) Operation() *operationRecord {
	return w.operation
}
