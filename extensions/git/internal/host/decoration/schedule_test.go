package decoration_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
)

func TestScheduleGetReturnsTheChipsPushedOnAThread(t *testing.T) {
	source := fake.NewDecorations(fake.NewFaults())
	icon := "git-pull-request"
	action := "git.openReview"
	thread := fake.Target{Kind: fake.TargetThread, ID: "t1"}
	rootfix.RequireEqual(t, source.Set(thread, "thread-header.chips", []fake.Decoration{
		{Chip: &fake.Chip{Icon: &icon, Action: &action}},
		{Badge: &fake.Badge{Tone: "muted"}},
	}), nil)
	got := decoration.NewSchedule(rootfix.TableOf(source)).Get(schedule.Target{Kind: schedule.TargetThread, ID: "t1"}, "thread-header.chips")
	rootfix.RequireEqual(t, got, []schedule.Decoration{{Chip: &schedule.Chip{Icon: &icon, Action: &action}}})
}

func TestScheduleGetIsEmptyWithNothingPushedOrAnUnknownTarget(t *testing.T) {
	schedules := decoration.NewSchedule(rootfix.TableOf(fake.NewDecorations(fake.NewFaults())))
	rootfix.RequireEqual(t, len(schedules.Get(schedule.Target{Kind: schedule.TargetThread, ID: "t1"}, "thread-header.chips")), 0)
	rootfix.RequireEqual(t, len(schedules.Get(schedule.Target{Kind: "panel", ID: "p"}, "thread-header.chips")), 0)
}

func TestScheduleClearRemovesTheSurface(t *testing.T) {
	source := fake.NewDecorations(fake.NewFaults())
	folder := fake.Target{Kind: fake.TargetFolder, ID: "f1"}
	rootfix.RequireEqual(t, source.Set(folder, "row.badges", []fake.Decoration{{Badge: &fake.Badge{Tone: "muted"}}}), nil)
	schedules := decoration.NewSchedule(rootfix.TableOf(source))
	rootfix.RequireEqual(t, schedules.Clear(schedule.Target{Kind: schedule.TargetFolder, ID: "f1"}, "row.badges"), nil)
	rootfix.RequireEqual(t, len(source.Get(folder, "row.badges")), 0)
	err := schedules.Clear(schedule.Target{Kind: "panel", ID: "p"}, "row.badges")
	var failure problem.Error
	rootfix.RequireEqual(t, errors.As(err, &failure), true)
	rootfix.RequireEqual(t, failure.Kind, problem.KindInvalid)
}
