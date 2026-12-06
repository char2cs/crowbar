package witbind

import "testing"

func TestGenEntryDirections(t *testing.T) {
	entry := &genEntry{}
	if entry.has(genLift) || entry.has(genLower) {
		t.Fatal("a new entry has no direction")
	}
	entry.mark(genLift)
	if !entry.has(genLift) || entry.has(genLower) {
		t.Fatalf("entry = %+v", entry)
	}
	entry.mark(genLower)
	if !entry.has(genLower) || !entry.Lower {
		t.Fatalf("entry = %+v", entry)
	}
}
