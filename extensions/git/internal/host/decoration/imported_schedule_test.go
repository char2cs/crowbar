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
	badge "github.com/char2cs/crowbar/extensions/git/internal/schedule/badge"
	pr "github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
	row "github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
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
	got := decoration.NewSchedule(decorationfake.TableOf(source)).Get(row.Target{Kind: row.TargetThread, ID: "t1"}, "thread-header.chips")
	requireEqual(t, got, []badge.Decoration{{Chip: &pr.Chip{Icon: &icon, Action: &action}}})
}

func TestScheduleGetIsEmptyWithNothingPushedOrAnUnknownTarget(t *testing.T) {
	schedules := decoration.NewSchedule(decorationfake.TableOf(domaindecoration.NewDecorations(fault.NewFaults())))
	requireEqual(t, len(schedules.Get(row.Target{Kind: row.TargetThread, ID: "t1"}, "thread-header.chips")), 0)
	requireEqual(t, len(schedules.Get(row.Target{Kind: "panel", ID: "p"}, "thread-header.chips")), 0)
}

func TestScheduleClearRemovesTheSurface(t *testing.T) {
	source := domaindecoration.NewDecorations(fault.NewFaults())
	folder := view.Target{Kind: view.TargetFolder, ID: "f1"}
	requireEqual(t, source.Set(folder, "row.badges", []domaindecoration.Decoration{{Badge: &domaindecoration.Badge{Tone: "muted"}}}), nil)
	schedules := decoration.NewSchedule(decorationfake.TableOf(source))
	requireEqual(t, schedules.Clear(row.Target{Kind: row.TargetFolder, ID: "f1"}, "row.badges"), nil)
	requireEqual(t, len(source.Get(folder, "row.badges")), 0)
	err := schedules.Clear(row.Target{Kind: "panel", ID: "p"}, "row.badges")
	var failure problem.Error
	requireEqual(t, errors.As(err, &failure), true)
	requireEqual(t, failure.Kind, problem.KindInvalid)
}

func TestNewScheduleReadsNothingFromAnEmptySurface(t *testing.T) {
	schedules := decoration.NewSchedule(decorationfake.TableOf(domaindecoration.NewDecorations(fault.NewFaults())))
	requireEqual(t, len(schedules.Get(row.Target{Kind: row.TargetThread, ID: "t1"}, "thread-header.chips")), 0)
}
