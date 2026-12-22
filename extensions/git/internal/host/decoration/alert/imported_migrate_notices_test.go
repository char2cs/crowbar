package alert_test

import (
	"testing"

	decorationfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/alert"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/report"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/pair"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/view"
)

func TestMigrateNoticesSetPushesTheNoticeOnTheThread(t *testing.T) {
	source := decoration.NewDecorations(fault.NewFaults())
	notices := alert.NewMigrateNotices(decorationfake.TableOf(source))
	notice := report.Notice{Text: "Moved", Tone: report.ToneNeutral, TurnID: "turn-9", Params: []report.Param{{Key: "k", Value: "v"}}}
	requireEqual(t, notices.Set("t1", notice), nil)
	requireEqual(t, source.Get(view.Target{Kind: view.TargetThread, ID: "t1"}, "thread.notices"), []decoration.Decoration{
		{Notice: &view.Notice{Text: "Moved", Tone: "neutral", TurnID: pointerTo("turn-9"), Params: []pair.Pair{{Key: "k", Value: "v"}}}},
	})
}
