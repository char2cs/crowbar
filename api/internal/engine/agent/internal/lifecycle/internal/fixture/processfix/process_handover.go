package processfix

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
)

type FakeExits struct {
	Reconciled []string
	Unheld     []string
	Reason     string
	OnUnheld   func(runnerID string)
}

func (e *FakeExits) Reconcile(
	_ context.Context,
	runnerID string,
) string {
	e.Reconciled = append(e.Reconciled, runnerID)
	return e.Reason
}

func (e *FakeExits) EndUnheld(
	_ context.Context,
	runnerID string,
) {
	e.Unheld = append(e.Unheld, runnerID)
	if e.OnUnheld != nil {
		e.OnUnheld(runnerID)
	}
}

func (e *FakeExits) OnExit(
	_ string,
	_ string,
	_ string,
	_ runlive.ResumeWatch,
) (
	onExit func(int, string),
) {
	return func(
		_ int,
		_ string,
	) {
	}
}
