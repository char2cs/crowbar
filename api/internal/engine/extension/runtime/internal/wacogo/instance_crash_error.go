package wacogo

import "fmt"

type InstanceCrashError struct {
	Action string
	Cause  error
}

func (e *InstanceCrashError) Error() string {
	return fmt.Sprintf("%s crashed: %v", e.Action, e.Cause)
}

func (e *InstanceCrashError) Unwrap() error {
	return e.Cause
}
