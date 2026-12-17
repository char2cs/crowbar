package killwrite

import "context"

type Point struct {
	Name    string
	Acks    func(fireErr error) bool
	Seed    func(context.Context, *World) (Scenario, error)
	Fire    func(context.Context, *World, Scenario) error
	Applied func(Scenario, Snapshot) bool
	Intact  func(Scenario, Snapshot) error
}

func (p Point) acknowledged(
	fireErr error,
) bool {
	if p.Acks == nil {
		return fireErr == nil
	}
	return p.Acks(fireErr)
}
