package world

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/snapshot"
)

type Point struct {
	Name    string
	Acks    func(fireErr error) bool
	Seed    func(context.Context, *World) (Scenario, error)
	Fire    func(context.Context, *World, Scenario) error
	Applied func(Scenario, snapshot.Snapshot) bool
	Intact  func(Scenario, snapshot.Snapshot) error
}

func (p Point) Acknowledged(
	fireErr error,
) bool {
	if p.Acks == nil {
		return fireErr == nil
	}
	return p.Acks(fireErr)
}
