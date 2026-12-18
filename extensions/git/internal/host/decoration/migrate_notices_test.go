package decoration_test

import (
	"testing"

	fakedecoration "github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/pair"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	decoration "github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate"
)

func TestMigrateNoticesSetPushesTheNoticeOnTheThread(t *testing.T) {
	source := fakedecoration.NewDecorations(fault.NewFaults())
	notices := decoration.NewMigrateNotices(tableOf(source))
	notice := migrate.Notice{Text: "Moved", Tone: migrate.ToneNeutral, TurnID: "turn-9", Params: []migrate.Param{{Key: "k", Value: "v"}}}
	requireEqual(t, notices.Set("t1", notice), nil)
	requireEqual(t, source.Get(view.Target{Kind: view.TargetThread, ID: "t1"}, "thread.notices"), []fakedecoration.Decoration{
		{Notice: &view.Notice{Text: "Moved", Tone: "neutral", TurnID: pointerTo("turn-9"), Params: []pair.Pair{{Key: "k", Value: "v"}}}},
	})
}
