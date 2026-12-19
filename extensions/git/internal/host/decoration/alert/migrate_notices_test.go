package alert_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/pair"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/alert"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/report"
)

func TestMigrateNoticesSetPushesTheNoticeOnTheThread(t *testing.T) {
	source := decoration.NewDecorations(fault.NewFaults())
	notices := alert.NewMigrateNotices(rootfix.TableOf(source))
	notice := report.Notice{Text: "Moved", Tone: report.ToneNeutral, TurnID: "turn-9", Params: []report.Param{{Key: "k", Value: "v"}}}
	rootfix.RequireEqual(t, notices.Set("t1", notice), nil)
	rootfix.RequireEqual(t, source.Get(view.Target{Kind: view.TargetThread, ID: "t1"}, "thread.notices"), []decoration.Decoration{
		{Notice: &view.Notice{Text: "Moved", Tone: "neutral", TurnID: rootfix.PointerTo("turn-9"), Params: []pair.Pair{{Key: "k", Value: "v"}}}},
	})
}
