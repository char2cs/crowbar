package lifecycle_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/combine"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/retry"
)

func TestRetryReadsWhatTheMergeSaved(t *testing.T) {
	w := rootfix.NewWorld()
	w.Faults["merge"] = rootfix.ErrBoom
	if _, err := w.Service().Merge(combine.MergeRequest{Space: rootfix.Space, Key: rootfix.AKey}); err == nil {
		t.Fatalf("merge: want a failure")
	}
	w.States = nil
	err := w.Service().Retry(retry.Request{Space: rootfix.Space, Key: rootfix.AKey, RetryState: w.Operation.State})
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	if want := []string{"/w/a", "/r"}; !slices.Equal(w.Restored, want) {
		t.Fatalf("restored = %v, want %v", w.Restored, want)
	}
	if want := []string{"wt:a=ready:", "repo:/r=ready:"}; !slices.Equal(w.States, want) {
		t.Fatalf("states = %v, want %v", w.States, want)
	}
}
