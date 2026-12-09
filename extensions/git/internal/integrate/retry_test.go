package integrate_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate"
)

type retryCase struct {
	name      string
	key       string
	state     string
	faults    map[string]error
	failed    bool
	restored  []string
	refreshed []string
	states    []string
	warned    bool
}

func (tc retryCase) run(t *testing.T) {
	w := newWorld()
	for name, fault := range tc.faults {
		w.faults[name] = fault
	}
	err := w.service().Retry(integrate.RetryRequest{Space: space, Key: tc.key, RetryState: tc.state})
	if (err != nil) != tc.failed {
		t.Fatalf("err = %v, want failure %v", err, tc.failed)
	}
	if !slices.Equal(w.restored, tc.restored) {
		t.Fatalf("restored = %v, want %v", w.restored, tc.restored)
	}
	if !slices.Equal(w.refreshed, tc.refreshed) {
		t.Fatalf("refreshed = %v, want %v", w.refreshed, tc.refreshed)
	}
	if !slices.Equal(w.states, tc.states) {
		t.Fatalf("states = %v, want %v", w.states, tc.states)
	}
	if (len(w.warns) > 0) != tc.warned {
		t.Fatalf("warns = %v, want warned %v", w.warns, tc.warned)
	}
	if w.started+len(w.merges)+len(w.reparents) != 0 {
		t.Fatalf("a retry re-ran work: merges=%v reparents=%v ops=%d", w.merges, w.reparents, w.started)
	}
}

func TestRetry(t *testing.T) {
	cases := []retryCase{
		{
			name:      "restores both folders of a lapsed merge and marks them ready",
			key:       aKey,
			state:     saved(aKey, repoKey),
			restored:  []string{"/w/a", "/r"},
			refreshed: []string{aKey, repoKey},
			states:    []string{"wt:a=ready:", "repo:/r=ready:"},
		},
		{
			name:      "restores the moved folder of a lapsed reparent",
			key:       cKey,
			state:     saved(cKey),
			restored:  []string{"/w/c"},
			refreshed: []string{cKey},
			states:    []string{"wt:c=ready:"},
		},
		{
			name:      "falls back to the retried folder when no state was saved",
			key:       cKey,
			restored:  []string{"/w/c"},
			refreshed: []string{cKey},
			states:    []string{"wt:c=ready:"},
		},
		{
			name:      "skips the restore of a folder that is gone",
			key:       aKey,
			state:     saved(aKey, "wt:gone"),
			restored:  []string{"/w/a"},
			refreshed: []string{aKey, "wt:gone"},
			states:    []string{"wt:a=ready:", "wt:gone=ready:"},
		},
		{
			name:      "a refresh failure is logged and the folders still become ready",
			key:       cKey,
			state:     saved(cKey),
			faults:    map[string]error{"refresh": errBoom},
			restored:  []string{"/w/c"},
			refreshed: []string{cKey},
			states:    []string{"wt:c=ready:"},
			warned:    true,
		},
		{
			name:     "a restore failure leaves the folders failed",
			key:      cKey,
			state:    saved(cKey),
			faults:   map[string]error{"restore:/w/c": errBoom},
			failed:   true,
			restored: []string{"/w/c"},
		},
		{name: "a state that is not JSON", key: cKey, state: "{", failed: true},
		{name: "folders that cannot be listed", key: cKey, faults: map[string]error{"list": errBoom}, failed: true},
		{
			name:      "folders that cannot be marked ready",
			key:       cKey,
			state:     saved(cKey),
			faults:    map[string]error{"state:ready": errBoom},
			failed:    true,
			restored:  []string{"/w/c"},
			refreshed: []string{cKey},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
