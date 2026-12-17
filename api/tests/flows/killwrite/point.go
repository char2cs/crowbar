package killwrite

import "context"

type Point struct {
	Name    string
	Async   bool
	Seed    func(context.Context, *World) (Scenario, error)
	Fire    func(context.Context, *World, Scenario) error
	Applied func(Scenario, Snapshot) bool
	Intact  func(Scenario, Snapshot) error
}
