package change_test

import (
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/review"
)

func TestThreadCountsAreOpenThreadsPerFile(t *testing.T) {
	w := newWorld()
	w.threads = []review.Thread{
		{ID: "1", FilePath: "a.ts", Status: review.StatusOpen},
		{ID: "2", FilePath: "a.ts", Status: review.StatusOpen},
		{ID: "3", FilePath: "a.ts", Status: review.StatusResolved},
		{ID: "4", FilePath: "b.ts", Status: review.StatusResolved},
		{ID: "5", FilePath: "c.ts", Status: review.StatusOpen},
		{ID: "6", Status: review.StatusOpen},
	}
	want := map[string]int{"a.ts": 2, "c.ts": 1}
	if got := read(t, w, childKey).Threads; !reflect.DeepEqual(got, want) {
		t.Fatalf("threads = %v, want %v", got, want)
	}
}
