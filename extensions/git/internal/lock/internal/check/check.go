package check

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/veto"
)

const (
	writeRefusal  = "workspace locked"
	mergeRefusal  = "parent is locked"
	changeRefusal = "workspace is locked"
)

func (s *Checker) Check(
	owner string,
	operation scope.Operation,
) error {
	current, err := s.Records.Load(owner)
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
	}
	return changeRefusal
}
