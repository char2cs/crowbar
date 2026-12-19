package starter

import (
	"context"
)

type StubEngine struct {
	Addr      string
	Stopped   bool
	HealthErr error
	StopErr   error
	Probes    int
}

func (e *StubEngine) PID() int {
	return 1
}

func (e *StubEngine) WaitHealthy(
	context.Context,
) error {
	e.Probes++
	if e.Probes > 1 {
		return e.HealthErr
	}
	return nil
}

func (e *StubEngine) Stop(
	context.Context,
) error {
	e.Stopped = true
	return e.StopErr
}

func (e *StubEngine) Address() string {
	return e.Addr
}
