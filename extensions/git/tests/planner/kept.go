package planner

import (
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
)

type kept struct {
	world *World
}

func (k kept) Load(folder string) (
	record pr.Record,
	found bool,
	err error,
) {
	record, found = k.world.Kept[folder]
	return record, found, k.world.Failures["load"]
}

func (k kept) Save(
	folder string,
	record pr.Record,
) error {
	k.world.Kept[folder] = record
	return k.world.Failures["save"]
}
