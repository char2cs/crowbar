package host

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
)

type ScheduleScreen struct {
	Host *fake.Host
}

func (s ScheduleScreen) Get(
	target schedule.Target,
	surface string,
) (items []schedule.Decoration) {
	for _, shown := range s.Host.Decorations.Get(fakeTargetOf(target.Kind, target.ID, target.Path), surface) {
		if shown.Chip != nil {
			items = append(items, schedule.Decoration{Chip: &schedule.Chip{Icon: shown.Chip.Icon, Action: shown.Chip.Action}})
		}
	}
	return items
}

func (s ScheduleScreen) Clear(
	target schedule.Target,
	surface string,
) error {
	return s.Host.Decorations.Clear(fakeTargetOf(target.Kind, target.ID, target.Path), surface)
}
