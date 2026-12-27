package decoration_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	row "github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
	domaindecoration "github.com/char2cs/crowbar/extensions/git/tests/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/view"
)

func TestScheduleClearRemovesTheSurface(t *testing.T) {
	source := domaindecoration.NewDecorations(fault.NewFaults())
	folder := view.Target{Kind: view.TargetFolder, ID: "f1"}
	requireEqual(t, source.Set(folder, "row.badges", []domaindecoration.Decoration{{Badge: &domaindecoration.Badge{Tone: "muted"}}}), nil)
	schedules := decoration.NewSchedule(domaindecoration.Table(source))
	requireEqual(t, schedules.Clear(row.Target{Kind: row.TargetFolder, ID: "f1"}, "row.badges"), nil)
	requireEqual(t, len(source.Get(folder, "row.badges")), 0)
	err := schedules.Clear(row.Target{Kind: "panel", ID: "p"}, "row.badges")
	var failure problem.Error
	requireEqual(t, errors.As(err, &failure), true)
	requireEqual(t, failure.Kind, problem.KindInvalid)
}
