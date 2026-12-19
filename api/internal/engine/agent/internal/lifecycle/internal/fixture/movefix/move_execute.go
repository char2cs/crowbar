package movefix

import (
	"context"
)

type FakeMoveApplier struct {
	ApplyErr error
	Applied  []string
	Notes    []string
	Failed   []string
}

func (a *FakeMoveApplier) ApplyMove(
	_ context.Context,
	id string,
	requestID string,
	note string,
) error {
	a.Applied = append(a.Applied, id+"/"+requestID)
	a.Notes = append(a.Notes, note)
	return a.ApplyErr
}

func (a *FakeMoveApplier) FailMove(
	_ context.Context,
	id string,
	requestID string,
	reason string,
) error {
	a.Failed = append(a.Failed, id+"/"+requestID+"/"+reason)
	return nil
}
