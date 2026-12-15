package search_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func TestRequestRefusesWhatItCannotDecode(t *testing.T) {
	cases := []actionCase{
		{name: "no folder", values: `{"query":"x"}`, bare: true, kind: guest.KindInvalid},
		{name: "malformed values", values: `{`, kind: guest.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
