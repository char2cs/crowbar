package retry_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/retry"
	"github.com/char2cs/crowbar/extensions/git/tests/integration"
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
	w := integration.NewWorld()
	for name, fault := range tc.faults {
		w.Fail(name, fault)
	}
	err := newRetrier(w).Retry(retry.Request{Space: integration.Space, Key: tc.key, RetryState: tc.state})
	if (err != nil) != tc.failed {
		t.Fatalf("err = %v, want failure %v", err, tc.failed)
	}
	if !slices.Equal(w.Restored(), tc.restored) {
		t.Fatalf("restored = %v, want %v", w.Restored(), tc.restored)
	}
	if !slices.Equal(w.Refreshed(), tc.refreshed) {
		t.Fatalf("refreshed = %v, want %v", w.Refreshed(), tc.refreshed)
	}
	if !slices.Equal(w.States(), tc.states) {
		t.Fatalf("states = %v, want %v", w.States(), tc.states)
	}
	if (len(w.Warns()) > 0) != tc.warned {
		t.Fatalf("warns = %v, want warned %v", w.Warns(), tc.warned)
	}
	if w.Started()+len(w.Merges())+len(w.Reparents()) != 0 {
		t.Fatalf("a retry re-ran work: merges=%v reparents=%v ops=%d", w.Merges(), w.Reparents(), w.Started())
	}
}

func TestRetry(t *testing.T) {
	cases := []retryCase{
		{
			name:      "restores both folders of a lapsed merge and marks them ready",
			key:       integration.AKey,
			state:     integration.Saved(integration.AKey, integration.RepoKey),
			restored:  []string{"/w/a", "/r"},
			refreshed: []string{integration.AKey, integration.RepoKey},
			states:    []string{"wt:a=ready:", "repo:/r=ready:"},
		},
		{
			name:      "restores the moved folder of a lapsed reparent",
			key:       integration.CKey,
			state:     integration.Saved(integration.CKey),
			restored:  []string{"/w/c"},
			refreshed: []string{integration.CKey},
			states:    []string{"wt:c=ready:"},
		},
		{
			name:      "falls back to the retried folder when no state was saved",
			key:       integration.CKey,
			restored:  []string{"/w/c"},
			refreshed: []string{integration.CKey},
			states:    []string{"wt:c=ready:"},
		},
		{
			name:      "skips the restore of a folder that is gone",
			key:       integration.AKey,
			state:     integration.Saved(integration.AKey, "wt:gone"),
			restored:  []string{"/w/a"},
			refreshed: []string{integration.AKey, "wt:gone"},
			states:    []string{"wt:a=ready:", "wt:gone=ready:"},
		},
		{
			name:      "a refresh failure is logged and the folders still become ready",
			key:       integration.CKey,
			state:     integration.Saved(integration.CKey),
			faults:    map[string]error{"refresh": integration.ErrBoom},
			restored:  []string{"/w/c"},
			refreshed: []string{integration.CKey},
			states:    []string{"wt:c=ready:"},
			warned:    true,
		},
		{
			name:     "a restore failure leaves the folders failed",
			key:      integration.CKey,
			state:    integration.Saved(integration.CKey),
			faults:   map[string]error{"restore:/w/c": integration.ErrBoom},
			failed:   true,
			restored: []string{"/w/c"},
		},
		{name: "a state that is not JSON", key: integration.CKey, state: "{", failed: true},
		{name: "folders that cannot be listed", key: integration.CKey, faults: map[string]error{"list": integration.ErrBoom}, failed: true},
		{
			name:      "folders that cannot be marked ready",
			key:       integration.CKey,
			state:     integration.Saved(integration.CKey),
			faults:    map[string]error{"state:ready": integration.ErrBoom},
			failed:    true,
			restored:  []string{"/w/c"},
			refreshed: []string{integration.CKey},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
