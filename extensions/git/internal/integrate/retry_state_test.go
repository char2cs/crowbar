package integrate_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate"
)

func TestRetryReadsWhatTheMergeSaved(t *testing.T) {
	w := newWorld()
	w.faults["merge"] = errBoom
	if _, err := w.service().Merge(integrate.MergeRequest{Space: space, Key: aKey}); err == nil {
		t.Fatalf("merge: want a failure")
	}
	w.states = nil
	err := w.service().Retry(integrate.RetryRequest{Space: space, Key: aKey, RetryState: w.operation.state})
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	if want := []string{"/w/a", "/r"}; !slices.Equal(w.restored, want) {
		t.Fatalf("restored = %v, want %v", w.restored, want)
	}
	if want := []string{"wt:a=ready:", "repo:/r=ready:"}; !slices.Equal(w.states, want) {
		t.Fatalf("states = %v, want %v", w.states, want)
	}
}
