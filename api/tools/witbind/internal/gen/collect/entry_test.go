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

func TestEntryOnly(t *testing.T) {
	both := &Entry{Key: "K", Lift: true, Lower: true}
	lifted, kept := both.Only(Lift)
	onlyLifted := kept && lifted.Lift && !lifted.Lower
	if !onlyLifted || !both.Lower {
		t.Fatalf("lifted = %+v kept = %v", lifted, kept)
	}
	if _, kept = (&Entry{Lift: true}).Only(Lower); kept {
		t.Fatal("an entry without the direction is dropped")
	}
}
