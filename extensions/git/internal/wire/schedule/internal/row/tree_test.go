package row_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	wirerow "github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/row"
)

func TestATreeFindsAFolderByIDAndByKey(t *testing.T) {
	tree := wirerow.Tree{{ID: "f1", Spec: spec.Spec{Key: "a"}}, {ID: "f2", Spec: spec.Spec{Key: "b"}}}
	if found, ok := tree.ByID("f2"); !ok || found.Spec.Key != "b" {
		t.Fatalf("f2 = %+v, %v", found, ok)
	}
	if found, ok := tree.ByKey("a"); !ok || found.ID != "f1" {
		t.Fatalf("a = %+v, %v", found, ok)
	}
	_, byID := tree.ByID("f3")
	_, byKey := tree.ByKey("c")
	if byID || byKey {
		t.Fatal("a missing folder was found")
	}
}
