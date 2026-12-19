package alert_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	decorationfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/alert"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/report"
)

func TestNoticeOmitsAbsentActionAndTurn(t *testing.T) {
	source := decoration.NewDecorations(fault.NewFaults())
	notices := alert.NewMigrateNotices(decorationfake.TableOf(source))
	requireEqual(t, notices.Set("t1", report.Notice{Text: "Moved", Tone: report.ToneNeutral}), nil)
	stored := source.Get(view.Target{Kind: view.TargetThread, ID: "t1"}, "thread.notices")
	requireEqual(t, *stored[0].Notice, view.Notice{Text: "Moved", Tone: "neutral"})
}
