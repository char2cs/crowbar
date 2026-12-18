package search_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

func TestRequestRefusesWhatItCannotDecode(t *testing.T) {
	cases := []actionCase{
		{name: "no folder", values: `{"query":"x"}`, bare: true, kind: problem.KindInvalid},
		{name: "malformed values", values: `{`, kind: problem.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
