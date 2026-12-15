package diff_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func TestRequestRefusesWhatItCannotDecode(t *testing.T) {
	cases := []actionCase{
		{name: "diff without a folder", action: diff.ActionDiff, bare: true, values: `{"view":"files"}`, kind: guest.KindInvalid},
		{name: "log without a folder", action: diff.ActionLog, bare: true, values: `{}`, kind: guest.KindInvalid},
		{name: "malformed diff values", action: diff.ActionDiff, values: `{`, kind: guest.KindInvalid},
		{name: "malformed log values", action: diff.ActionLog, values: `[`, kind: guest.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
