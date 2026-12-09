package lock

import "fmt"

const (
	writeRefusal  = "workspace locked"
	mergeRefusal  = "parent is locked"
	changeRefusal = "workspace is locked"
)

func (s *Service) Check(
	owner string,
	operation Operation,
) error {
	current, err := s.records.load(owner)
	if err != nil {
		return fmt.Errorf("lock: check %s: %w", operation, err)
	}
	if !current.locked() {
		return nil
	}
	return RefusedError{Operation: operation, Reason: refusalFor(operation)}
}

func refusalFor(operation Operation) string {
	switch operation {
	case Commit:
		return writeRefusal
	case MergeInto:
		return mergeRefusal
	}
	return changeRefusal
}
