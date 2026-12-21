package decoration_test

import (
	"testing"

	row "github.com/char2cs/crowbar/extensions/git/internal/schedule/row"

	domaindecoration "github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	decorationfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
)

func TestNewScheduleReadsNothingFromAnEmptySurface(t *testing.T) {
	schedules := decoration.NewSchedule(decorationfake.TableOf(domaindecoration.NewDecorations(fault.NewFaults())))
	requireEqual(t, len(schedules.Get(row.Target{Kind: row.TargetThread, ID: "t1"}, "thread-header.chips")), 0)
}
