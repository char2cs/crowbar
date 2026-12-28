package double_test

import (
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/tool/filescope"
	"github.com/char2cs/crowbar/extensions/git/tests/double"
)

func TestScopesAnswerWithAWindowAndWithOneFile(t *testing.T) {
	scopes := &double.Scopes{Held: filescope.Scope{
		Files:   []filescope.ScopeFile{{Path: "a"}, {Path: "b"}, {Path: "c"}},
		Outline: []filescope.FileOutline{{Path: "b", OldPath: "was"}},
	}}

	middle, _ := scopes.Scope("space", "owner", 1, 1)
	past, _ := scopes.Scope("space", "owner", 9, 1)
	file, found, _ := scopes.Outline("space", "owner", "was")
	_, other, _ := scopes.Outline("space", "owner", "z")

	if want := (filescope.Scope{Files: []filescope.ScopeFile{{Path: "b"}}, Outline: scopes.Held.Outline, Total: 3}); !reflect.DeepEqual(middle, want) {
		t.Fatalf("middle = %+v, want %+v", middle, want)
	}
	if len(past.Files) != 0 || scopes.Owner != "owner" {
		t.Fatalf("past = %+v, owner = %q", past, scopes.Owner)
	}
	if [2]bool{found, other} != [2]bool{true, false} || file.Path != "b" {
		t.Fatalf("file = %+v, %v; other = %v", file, found, other)
	}
}
