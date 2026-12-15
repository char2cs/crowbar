package decoration_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	decoration "github.com/char2cs/crowbar/extensions/git/internal/host/decorations"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate"
)

func TestNoticeOmitsAbsentActionAndTurn(t *testing.T) {
	source := fake.NewDecorations(fake.NewFaults())
	notices := decoration.NewMigrateNotices(tableOf(source))
	requireEqual(t, notices.Set("t1", migrate.Notice{Text: "Moved", Tone: migrate.ToneNeutral}), nil)
	stored := source.Get(fake.Target{Kind: fake.TargetThread, ID: "t1"}, "thread.notices")
	requireEqual(t, *stored[0].Notice, fake.Notice{Text: "Moved", Tone: "neutral"})
}
