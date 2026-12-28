package scan_test

import (
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/diff/scan"
)

func TestAPageGoesOnWithTheNextOne(t *testing.T) {
	first := scan.Page{Files: []scan.ChangedFile{{Path: "a"}}, Next: &scan.Position{Path: "b"}}
	rest := scan.Page{Files: []scan.ChangedFile{{Path: "b"}}, Next: &scan.Position{Path: "c", Untracked: true}}

	joined := first.With(rest)

	want := scan.Page{Files: []scan.ChangedFile{{Path: "a"}, {Path: "b"}}, Next: &scan.Position{Path: "c", Untracked: true}}
	if !reflect.DeepEqual(joined, want) {
		t.Fatalf("page = %+v, want %+v", joined, want)
	}
}
