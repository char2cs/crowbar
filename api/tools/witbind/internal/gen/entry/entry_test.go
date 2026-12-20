package entry

import "testing"

func TestGenEntryDirections(t *testing.T) {
	item := &Entry{}
	if item.Has(Lift) || item.Has(Lower) {
		t.Fatal("a new entry has no direction")
	}
	item.Mark(Lift)
	if !item.Has(Lift) || item.Has(Lower) {
		t.Fatalf("entry = %+v", item)
	}
	item.Mark(Lower)
	if !item.Has(Lower) || !item.Lower {
		t.Fatalf("entry = %+v", item)
	}
}
