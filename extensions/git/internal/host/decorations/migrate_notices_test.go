package decoration_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	decoration "github.com/char2cs/crowbar/extensions/git/internal/host/decorations"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate"
)

func TestMigrateNoticesSetPushesTheNoticeOnTheThread(t *testing.T) {
	source := fake.NewDecorations(fake.NewFaults())
	notices := decoration.NewMigrateNotices(tableOf(source))
	notice := migrate.Notice{Text: "Moved", Tone: migrate.ToneNeutral, TurnID: "turn-9", Params: []migrate.Param{{Key: "k", Value: "v"}}}
	requireEqual(t, notices.Set("t1", notice), nil)
	requireEqual(t, source.Get(fake.Target{Kind: fake.TargetThread, ID: "t1"}, "thread.notices"), []fake.Decoration{
		{Notice: &fake.Notice{Text: "Moved", Tone: "neutral", TurnID: pointerTo("turn-9"), Params: []fake.Pair{{Key: "k", Value: "v"}}}},
	})
}
