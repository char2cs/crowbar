package decoration_test

import (
	"errors"
	"testing"

	fakedecoration "github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	decoration "github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
)

func TestScheduleGetReturnsTheChipsPushedOnAThread(t *testing.T) {
	source := fakedecoration.NewDecorations(fault.NewFaults())
	icon := "git-pull-request"
	action := "git.openReview"
	thread := view.Target{Kind: view.TargetThread, ID: "t1"}
	requireEqual(t, source.Set(thread, "thread-header.chips", []fakedecoration.Decoration{
		{Chip: &fakedecoration.Chip{Icon: &icon, Action: &action}},
		{Badge: &fakedecoration.Badge{Tone: "muted"}},
	}), nil)
	got := decoration.NewSchedule(tableOf(source)).Get(schedule.Target{Kind: schedule.TargetThread, ID: "t1"}, "thread-header.chips")
	requireEqual(t, got, []schedule.Decoration{{Chip: &schedule.Chip{Icon: &icon, Action: &action}}})
}

func TestScheduleGetIsEmptyWithNothingPushedOrAnUnknownTarget(t *testing.T) {
	schedules := decoration.NewSchedule(tableOf(fakedecoration.NewDecorations(fault.NewFaults())))
	requireEqual(t, len(schedules.Get(schedule.Target{Kind: schedule.TargetThread, ID: "t1"}, "thread-header.chips")), 0)
	requireEqual(t, len(schedules.Get(schedule.Target{Kind: "panel", ID: "p"}, "thread-header.chips")), 0)
}

func TestScheduleClearRemovesTheSurface(t *testing.T) {
	source := fakedecoration.NewDecorations(fault.NewFaults())
	folder := view.Target{Kind: view.TargetFolder, ID: "f1"}
	requireEqual(t, source.Set(folder, "row.badges", []fakedecoration.Decoration{{Badge: &fakedecoration.Badge{Tone: "muted"}}}), nil)
	schedules := decoration.NewSchedule(tableOf(source))
	requireEqual(t, schedules.Clear(schedule.Target{Kind: schedule.TargetFolder, ID: "f1"}, "row.badges"), nil)
	requireEqual(t, len(source.Get(folder, "row.badges")), 0)
	err := schedules.Clear(schedule.Target{Kind: "panel", ID: "p"}, "row.badges")
	var failure guest.Error
	requireEqual(t, errors.As(err, &failure), true)
	requireEqual(t, failure.Kind, guest.KindInvalid)
}
