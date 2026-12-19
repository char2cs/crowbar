package decoration_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	decorationfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/migrate/report"
)

func TestNoticesPushOnTheThreadSurface(t *testing.T) {
	cases := []struct {
		name string
		push func(imports decoration.Imports) error
		want fake.Notice
	}{
		{
			"branch out",
			func(imports decoration.Imports) error {
				return decoration.NewBranchOutNotices(imports).Set("t1", branchout.Notice{Text: "Branched", Tone: branchout.ToneNeutral})
			},
			fake.Notice{Text: "Branched", Tone: "neutral"},
		},
		{
			"migrate",
			func(imports decoration.Imports) error {
				return decoration.NewMigrateNotices(imports).Set("t1", report.Notice{Text: "Moved", Tone: report.ToneNeutral})
			},
			fake.Notice{Text: "Moved", Tone: "neutral"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := fake.NewDecorations(fake.NewFaults())
			requireEqual(t, tc.push(decorationfake.TableOf(source)), nil)
			stored := source.Get(fake.Target{Kind: fake.TargetThread, ID: "t1"}, "thread.notices")
			requireEqual(t, len(stored), 1)
			requireEqual(t, *stored[0].Notice, tc.want)
		})
	}
}
