package check

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
)

const (
	writeRefusal  = "workspace locked"
	mergeRefusal  = "parent is locked"
	changeRefusal = "workspace is locked"
)

func (s checker) Check(
	owner string,
	operation scope.Operation,
) error {
	current, err := s.records.Load(owner)
	if err != nil {
		return fmt.Errorf("lock: check %s: %w", operation, err)
	}
	if !current.Locked() {
		return nil
	}
	return veto.RefusedError{Operation: operation, Reason: refusalFor(operation)}
}

func refusalFor(operation scope.Operation) string {
	switch operation {
	case scope.Commit:
		return writeRefusal
	case scope.MergeInto:
		return mergeRefusal
	case scope.Reparent, scope.Rename, scope.Remove:
	}
	return changeRefusal
}

func New(records Loader) Gate {
	return checker{records: records}
}
