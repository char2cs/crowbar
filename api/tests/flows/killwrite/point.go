package killwrite

import "context"

type Point struct {
	Name    string
	Seed    func(context.Context, *World) error
	Fire    func(context.Context, *World) error
	Applied func(*World, Snapshot) bool
	Intact  func(*World, Snapshot) error
}
