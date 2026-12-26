package halt

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
)

type Fault struct {
	Reason Reason
	Step   step.Step
	Cause  error
}

func (f *Fault) Error() string {
	return Message(f.Reason, f.Step, f.Cause)
}

func (f *Fault) Unwrap() error {
	return f.Cause
}
