package decoration_test

import (
	"testing"

	surface "github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout/notice"
	domaindecoration "github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	decorationfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/view"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/report"
)

func TestNoticesPushOnTheThreadSurface(t *testing.T) {
	cases := []struct {
		name string
		push func(imports surface.Imports) error
		want view.Notice
	}{
		{
			"branch out",
			func(imports surface.Imports) error {
				return decoration.NewBranchOutNotices(imports).Set("t1", notice.Notice{Text: "Branched", Tone: notice.ToneNeutral})
			},
			view.Notice{Text: "Branched", Tone: "neutral"},
		},
		{
			"migrate",
			func(imports surface.Imports) error {
				return decoration.NewMigrateNotices(imports).Set("t1", report.Notice{Text: "Moved", Tone: report.ToneNeutral})
			},
			view.Notice{Text: "Moved", Tone: "neutral"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := domaindecoration.NewDecorations(fault.NewFaults())
			requireEqual(t, tc.push(decorationfake.TableOf(source)), nil)
			stored := source.Get(view.Target{Kind: view.TargetThread, ID: "t1"}, "thread.notices")
			requireEqual(t, len(stored), 1)
			requireEqual(t, *stored[0].Notice, tc.want)
		})
	}
}
