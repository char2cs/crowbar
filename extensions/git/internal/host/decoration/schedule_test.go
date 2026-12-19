package decoration_test

import (
	"errors"
	"testing"

	domaindecoration "github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	decorationfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
)

func TestScheduleGetReturnsTheChipsPushedOnAThread(t *testing.T) {
	source := domaindecoration.NewDecorations(fault.NewFaults())
	icon := "git-pull-request"
	action := "git.openReview"
	thread := view.Target{Kind: view.TargetThread, ID: "t1"}
	requireEqual(t, source.Set(thread, "thread-header.chips", []domaindecoration.Decoration{
		{Chip: &domaindecoration.Chip{Icon: &icon, Action: &action}},
		{Badge: &domaindecoration.Badge{Tone: "muted"}},
	}), nil)
	got := decoration.NewSchedule(decorationfake.TableOf(source)).Get(schedule.Target{Kind: schedule.TargetThread, ID: "t1"}, "thread-header.chips")
	requireEqual(t, got, []schedule.Decoration{{Chip: &schedule.Chip{Icon: &icon, Action: &action}}})
}

func TestScheduleGetIsEmptyWithNothingPushedOrAnUnknownTarget(t *testing.T) {
	schedules := decoration.NewSchedule(decorationfake.TableOf(domaindecoration.NewDecorations(fault.NewFaults())))
	requireEqual(t, len(schedules.Get(schedule.Target{Kind: schedule.TargetThread, ID: "t1"}, "thread-header.chips")), 0)
	requireEqual(t, len(schedules.Get(schedule.Target{Kind: "panel", ID: "p"}, "thread-header.chips")), 0)
}

func TestScheduleClearRemovesTheSurface(t *testing.T) {
	source := domaindecoration.NewDecorations(fault.NewFaults())
	folder := view.Target{Kind: view.TargetFolder, ID: "f1"}
	requireEqual(t, source.Set(folder, "row.badges", []domaindecoration.Decoration{{Badge: &domaindecoration.Badge{Tone: "muted"}}}), nil)
	schedules := decoration.NewSchedule(decorationfake.TableOf(source))
	requireEqual(t, schedules.Clear(schedule.Target{Kind: schedule.TargetFolder, ID: "f1"}, "row.badges"), nil)
	requireEqual(t, len(source.Get(folder, "row.badges")), 0)
	err := schedules.Clear(schedule.Target{Kind: "panel", ID: "p"}, "row.badges")
	var failure problem.Error
	requireEqual(t, errors.As(err, &failure), true)
	requireEqual(t, failure.Kind, problem.KindInvalid)
}
