package diff_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/side"
)

func TestFailuresMapToGuestKinds(t *testing.T) {
	const sidesValues = `{"view":"sides","path":"x"}`
	cases := []actionCase{
		{name: "patch without a path", action: diff.ActionDiff, values: `{"view":"patch"}`, kind: guest.KindInvalid},
		{
			name: "sides invalid", action: diff.ActionDiff, values: sidesValues, kind: guest.KindInvalid,
			sides: &fixedSides{err: side.InvalidError{Reason: "path leaves the repository"}},
		},
		{
			name: "sides not regular", action: diff.ActionDiff, values: sidesValues, kind: guest.KindRefused,
			sides: &fixedSides{err: side.NotRegularError{Path: "x"}},
		},
		{
			name: "sides too large", action: diff.ActionDiff, values: sidesValues, kind: guest.KindFailed,
			sides: &fixedSides{err: side.TooLargeError{Path: "x"}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
