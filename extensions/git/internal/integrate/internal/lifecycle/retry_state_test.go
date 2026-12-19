package lifecycle_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/combine"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/retry"
)

func TestRetryReadsWhatTheMergeSaved(t *testing.T) {
	w := fake.NewWorld()
	w.Fail("merge", fake.ErrBoom)
	if _, err := w.Service().Merge(combine.MergeRequest{Space: fake.Space, Key: fake.AKey}); err == nil {
		t.Fatalf("merge: want a failure")
	}
	w.ClearStates()
	err := w.Retrier().Retry(retry.Request{Space: fake.Space, Key: fake.AKey, RetryState: w.Operation().State()})
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	if want := []string{"/w/a", "/r"}; !slices.Equal(w.Restored(), want) {
		t.Fatalf("restored = %v, want %v", w.Restored(), want)
	}
	if want := []string{"wt:a=ready:", "repo:/r=ready:"}; !slices.Equal(w.States(), want) {
		t.Fatalf("states = %v, want %v", w.States(), want)
	}
}
