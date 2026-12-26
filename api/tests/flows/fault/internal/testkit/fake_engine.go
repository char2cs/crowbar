package testkit

import "context"

type FakeEngine struct {
	Pid       int
	HealthErr error
	StopErr   error
	Journal   *[]string
}

func (e *FakeEngine) PID() int {
	return e.Pid
}

func (e *FakeEngine) WaitHealthy(
	context.Context,
) error {
	*e.Journal = append(*e.Journal, "healthy")
	return e.HealthErr
}

func (e *FakeEngine) Stop(
	context.Context,
) error {
	*e.Journal = append(*e.Journal, "stop")
	return e.StopErr
}
