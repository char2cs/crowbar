package host

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	badge "github.com/char2cs/crowbar/extensions/git/internal/schedule/badge"
	pr "github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
	row "github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
)

type ScheduleScreen struct {
	Host *fake.Host
}

func (s ScheduleScreen) Get(
	target row.Target,
	surface string,
) (items []badge.Decoration) {
	for _, shown := range s.Host.Decorations.Get(fakeTargetOf(target.Kind, target.ID, target.Path), surface) {
		if shown.Chip != nil {
			items = append(items, badge.Decoration{Chip: &pr.Chip{Icon: shown.Chip.Icon, Action: shown.Chip.Action}})
		}
	}
	return items
}

func (s ScheduleScreen) Clear(
	target row.Target,
	surface string,
) error {
	return s.Host.Decorations.Clear(fakeTargetOf(target.Kind, target.ID, target.Path), surface)
}
