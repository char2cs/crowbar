package listing_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/listing"
)

type fileCase struct {
	path  string
	want  string
	added int
}

func (tc fileCase) run(t *testing.T) {
	built := everyChange(t)
	file, found, err := built.lister.File(built.repo.Dir(), built.base, tc.path)
	listing.RequireNoError(t, err)
	if found != (tc.want != "") {
		t.Fatalf("found = %v", found)
	}
	if file.Path != tc.want || file.Additions != tc.added {
		t.Fatalf("file = %+v, want %s", file, tc.want)
	}
}

func TestOneFileIsFoundUnderItsNameAndTheNameItHad(t *testing.T) {
	cases := []fileCase{
		{path: "my file.txt", want: "my file.txt", added: 1},
		{path: "dir/renamed.txt", want: "dir/renamed.txt"},
		{path: "dir/old.txt", want: "dir/renamed.txt"},
		{path: "new/text.txt", want: "new/text.txt", added: 1},
		{path: "other.txt"},
	}
	for _, tc := range cases {
		t.Run(tc.path, tc.run)
	}
}
