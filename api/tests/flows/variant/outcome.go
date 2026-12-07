package variant

import "errors"

var ErrSkipped = errors.New("variant: case skipped")

type Outcome struct {
	Job    Job
	Status Status
	Err    error
}

func outcomeOf(
	job Job,
	err error,
) Outcome {
	switch {
	case err == nil:
		return Outcome{Job: job, Status: StatusPassed}
	case errors.Is(err, ErrSkipped):
		return Outcome{Job: job, Status: StatusSkipped, Err: err}
	default:
		return Outcome{Job: job, Status: StatusFailed, Err: err}
	}
}
