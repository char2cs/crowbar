package turn

import "slices"

type Status string

const (
	StatusPending     Status = "pending"
	StatusRunning     Status = "running"
	StatusDone        Status = "done"
	StatusFailed      Status = "failed"
	StatusInterrupted Status = "interrupted"
)

func (s Status) successors() []Status {
	if s == StatusPending {
		return []Status{StatusRunning}
	}
	if s == StatusRunning {
		return []Status{StatusDone, StatusFailed, StatusInterrupted}
	}
	return nil
}

func (s Status) Next(to Status) (
	Status,
	bool,
) {
	if slices.Contains(s.successors(), to) {
		return to, true
	}
	return s, false
}
