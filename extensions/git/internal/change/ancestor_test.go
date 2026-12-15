package change_test

import (
	"reflect"
	"testing"
)

func TestReadWithoutOwnedParentHasNoParent(t *testing.T) {
	w := newWorld()
	delete(w.parents, childKey)
	payload := read(t, w, childKey)
	if payload.Parent != nil || payload.Merge.Parent != nil {
		t.Fatalf("payload = %+v", payload)
	}
	if got := text(payload.Merge.Blocked); got != "Nothing to merge yet — this branch has no changes." {
		t.Fatalf("blocked = %q", got)
	}
}

func TestReadBasesTheForkPointOnTheOwnedParentBranch(t *testing.T) {
	w := newWorld()
	payload := read(t, w, childKey)
	if text(payload.Parent) != parentName || !reflect.DeepEqual(w.bases, []string{parentName}) {
		t.Fatalf("parent = %s, bases = %v", text(payload.Parent), w.bases)
	}
}
