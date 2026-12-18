package alert_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/alert"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/report"
)

func TestNoticeOmitsAbsentActionAndTurn(t *testing.T) {
	source := fake.NewDecorations(fake.NewFaults())
	notices := alert.NewMigrateNotices(rootfix.TableOf(source))
	rootfix.RequireEqual(t, notices.Set("t1", report.Notice{Text: "Moved", Tone: report.ToneNeutral}), nil)
	stored := source.Get(fake.Target{Kind: fake.TargetThread, ID: "t1"}, "thread.notices")
	rootfix.RequireEqual(t, *stored[0].Notice, fake.Notice{Text: "Moved", Tone: "neutral"})
}
