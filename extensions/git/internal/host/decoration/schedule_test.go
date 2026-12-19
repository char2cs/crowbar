package decoration_test

import (
	"errors"
	"testing"

	domaindecoration "github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
)

func TestScheduleGetReturnsTheChipsPushedOnAThread(t *testing.T) {
	source := domaindecoration.NewDecorations(fault.NewFaults())
	icon := "git-pull-request"
	action := "git.openReview"
	thread := view.Target{Kind: view.TargetThread, ID: "t1"}
	rootfix.RequireEqual(t, source.Set(thread, "thread-header.chips", []domaindecoration.Decoration{
		{Chip: &domaindecoration.Chip{Icon: &icon, Action: &action}},
		{Badge: &domaindecoration.Badge{Tone: "muted"}},
	}), nil)
	got := decoration.NewSchedule(rootfix.TableOf(source)).Get(schedule.Target{Kind: schedule.TargetThread, ID: "t1"}, "thread-header.chips")
	rootfix.RequireEqual(t, got, []schedule.Decoration{{Chip: &schedule.Chip{Icon: &icon, Action: &action}}})
}

func TestScheduleGetIsEmptyWithNothingPushedOrAnUnknownTarget(t *testing.T) {
	schedules := decoration.NewSchedule(rootfix.TableOf(domaindecoration.NewDecorations(fault.NewFaults())))
	rootfix.RequireEqual(t, len(schedules.Get(schedule.Target{Kind: schedule.TargetThread, ID: "t1"}, "thread-header.chips")), 0)
	rootfix.RequireEqual(t, len(schedules.Get(schedule.Target{Kind: "panel", ID: "p"}, "thread-header.chips")), 0)
}

func TestScheduleClearRemovesTheSurface(t *testing.T) {
	source := domaindecoration.NewDecorations(fault.NewFaults())
	folder := view.Target{Kind: view.TargetFolder, ID: "f1"}
	rootfix.RequireEqual(t, source.Set(folder, "row.badges", []domaindecoration.Decoration{{Badge: &domaindecoration.Badge{Tone: "muted"}}}), nil)
	schedules := decoration.NewSchedule(rootfix.TableOf(source))
	rootfix.RequireEqual(t, schedules.Clear(schedule.Target{Kind: schedule.TargetFolder, ID: "f1"}, "row.badges"), nil)
	rootfix.RequireEqual(t, len(source.Get(folder, "row.badges")), 0)
	err := schedules.Clear(schedule.Target{Kind: "panel", ID: "p"}, "row.badges")
	var failure problem.Error
	rootfix.RequireEqual(t, errors.As(err, &failure), true)
	rootfix.RequireEqual(t, failure.Kind, problem.KindInvalid)
}
