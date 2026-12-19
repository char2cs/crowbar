package alert_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	decorationfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/alert"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/report"
)

func TestNoticeOmitsAbsentActionAndTurn(t *testing.T) {
	source := fake.NewDecorations(fake.NewFaults())
	notices := alert.NewMigrateNotices(decorationfake.TableOf(source))
	requireEqual(t, notices.Set("t1", report.Notice{Text: "Moved", Tone: report.ToneNeutral}), nil)
	stored := source.Get(fake.Target{Kind: fake.TargetThread, ID: "t1"}, "thread.notices")
	requireEqual(t, *stored[0].Notice, fake.Notice{Text: "Moved", Tone: "neutral"})
}
