package probe

import "time"

type StepClock struct {
	at *time.Time
}

func (c StepClock) Now() time.Time {
	*c.at = c.at.Add(time.Second)
	return *c.at
}

func NewStepClock(
	at *time.Time,
) StepClock {
	return StepClock{at: at}
}
