package listing_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/listing"
)

type windowCase struct {
	offset int
	limit  int
	want   []string
}

func (tc windowCase) run(t *testing.T) {
	built := everyChange(t)
	files, total, err := built.lister.Window(built.repo.Dir(), built.base, tc.offset, tc.limit)
	listing.RequireNoError(t, err)
	if got := linesOf(files); !slices.Equal(got, tc.want) || total != len(everyLine()) {
		t.Fatalf("files = %q of %d, want %q of %d", got, total, tc.want, len(everyLine()))
	}
}

func TestAWindowStartsAtANumberAndTellsHowManyThereAre(t *testing.T) {
	cases := []windowCase{
		{offset: 0, limit: 2, want: everyLine()[:2]},
		{offset: 3, limit: 4, want: everyLine()[3:7]},
		{offset: 7, limit: 9, want: everyLine()[7:]},
		{offset: 8, limit: 9},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprint(tc.offset), tc.run)
	}
}
