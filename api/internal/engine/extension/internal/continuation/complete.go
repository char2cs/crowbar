package continuation

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func (t *Table) Complete(
	owner domain.ExtensionID,
	id string,
	value []byte,
) error {
	return t.finish(owner, id, outcome{value: value})
}

func (t *Table) Fail(
	owner domain.ExtensionID,
	id string,
	reason string,
) error {
	return t.finish(owner, id, outcome{err: fault.Failed{Reason: reason}})
}

func (t *Table) finish(
	owner domain.ExtensionID,
	id string,
	result outcome,
) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	w, err := t.owned(owner, id)
	if err != nil {
		return err
	}
	t.settleLocked(w, result)
	return nil
}
