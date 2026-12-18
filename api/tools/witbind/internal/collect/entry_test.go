package collect

import "testing"

func TestEntryDirections(t *testing.T) {
	entry := &Entry{}
	if entry.has(Lift) || entry.has(Lower) {
		t.Fatal("a new entry has no direction")
	}
	entry.mark(Lift)
	if !entry.has(Lift) || entry.has(Lower) {
		t.Fatalf("entry = %+v", entry)
	}
	entry.mark(Lower)
	if !entry.has(Lower) || !entry.Lower {
		t.Fatalf("entry = %+v", entry)
	}
}
