package invoke_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/invoke"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/thread"
)

func plainThreads(count int) (
	threads []thread.Thread,
) {
	threads = make([]thread.Thread, 0, count)
	for index := range count {
		threads = append(threads, thread.Thread{
			ID:        fmt.Sprintf("t%02d", index),
			FilePath:  "a.go",
			StartLine: 1,
			EndLine:   2,
			Side:      thread.SideRight,
			Messages:  []thread.Message{{Body: "hi"}},
		})
	}
	return threads
}

func TestListWindowNotes(t *testing.T) {
	tests := []struct {
		name  string
		total int
		args  string
		note  string
		shown int
	}{
		{"all", 3, `{}`, "Showing all 3 threads.\n", 3},
		{"first page", 3, `{"limit":1}`, "Showing threads 1-1 of 3. 2 not shown — call list_review_threads with offset=1 for the next page.\n", 1},
		{"last page", 3, `{"offset":2,"limit":5}`, "Showing threads 3-3 of 3. This is the last page.\n", 1},
		{"past the end", 3, `{"offset":9}`, "No threads at that offset; there are 3 in total. Call list_review_threads with offset below 3.\n", 0},
		{"negative offset", 3, `{"offset":-4}`, "Showing all 3 threads.\n", 3},
		{"default page size", 25, `{}`, "Showing threads 1-20 of 25. 5 not shown — call list_review_threads with offset=20 for the next page.\n", 20},
		{"limit ceiling", 60, `{"limit":500}`, "Showing threads 1-50 of 60. 10 not shown — call list_review_threads with offset=50 for the next page.\n", 50},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			built := newRig()
			built.threads.threads = plainThreads(tc.total)
			got := built.text(t, invoke.NameList, tc.args)
			equal(t, tc.note, got[:min(len(tc.note), len(got))])
			equal(t, tc.shown, strings.Count(got, "  right  unresolved  1\n"))
		})
	}
}
