package decoration_test

import (
	"testing"

	fakedecoration "github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	decoration "github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate"
)

func TestNoticeOmitsAbsentActionAndTurn(t *testing.T) {
	source := fakedecoration.NewDecorations(fault.NewFaults())
	notices := decoration.NewMigrateNotices(tableOf(source))
	requireEqual(t, notices.Set("t1", migrate.Notice{Text: "Moved", Tone: migrate.ToneNeutral}), nil)
	stored := source.Get(view.Target{Kind: view.TargetThread, ID: "t1"}, "thread.notices")
	requireEqual(t, *stored[0].Notice, view.Notice{Text: "Moved", Tone: "neutral"})
}
