package subagent

import "slices"

type Status string

const (
	Starting    Status = "starting"
	Running     Status = "running"
	Done        Status = "done"
	Failed      Status = "failed"
	Interrupted Status = "interrupted"
	Abandoned   Status = "abandoned"
)

func (s Status) successors() []Status {
	if s == Starting {
		return []Status{Running, Failed, Abandoned, Interrupted}
	}
	if s == Running {
		return []Status{Done, Failed, Interrupted}
	}
	if s == Abandoned {
		return nil
	}
	return []Status{Running}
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

func (s Status) Live() bool { return s == Starting || s == Running }
