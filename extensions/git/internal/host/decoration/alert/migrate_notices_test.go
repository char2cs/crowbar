package alert_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/alert"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/report"
)

func TestMigrateNoticesSetPushesTheNoticeOnTheThread(t *testing.T) {
	source := fake.NewDecorations(fake.NewFaults())
	notices := alert.NewMigrateNotices(rootfix.TableOf(source))
	notice := report.Notice{Text: "Moved", Tone: report.ToneNeutral, TurnID: "turn-9", Params: []report.Param{{Key: "k", Value: "v"}}}
	rootfix.RequireEqual(t, notices.Set("t1", notice), nil)
	rootfix.RequireEqual(t, source.Get(fake.Target{Kind: fake.TargetThread, ID: "t1"}, "thread.notices"), []fake.Decoration{
		{Notice: &fake.Notice{Text: "Moved", Tone: "neutral", TurnID: rootfix.PointerTo("turn-9"), Params: []fake.Pair{{Key: "k", Value: "v"}}}},
	})
}
