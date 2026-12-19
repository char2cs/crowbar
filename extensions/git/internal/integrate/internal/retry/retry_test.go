package retry_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/retry"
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
	w := fake.NewWorld()
	for name, fault := range tc.faults {
		w.Fail(name, fault)
	}
	err := w.Retrier().Retry(retry.Request{Space: fake.Space, Key: tc.key, RetryState: tc.state})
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
			key:       fake.AKey,
			state:     fake.Saved(fake.AKey, fake.RepoKey),
			restored:  []string{"/w/a", "/r"},
			refreshed: []string{fake.AKey, fake.RepoKey},
			states:    []string{"wt:a=ready:", "repo:/r=ready:"},
		},
		{
			name:      "restores the moved folder of a lapsed reparent",
			key:       fake.CKey,
			state:     fake.Saved(fake.CKey),
			restored:  []string{"/w/c"},
			refreshed: []string{fake.CKey},
			states:    []string{"wt:c=ready:"},
		},
		{
			name:      "falls back to the retried folder when no state was saved",
			key:       fake.CKey,
			restored:  []string{"/w/c"},
			refreshed: []string{fake.CKey},
			states:    []string{"wt:c=ready:"},
		},
		{
			name:      "skips the restore of a folder that is gone",
			key:       fake.AKey,
			state:     fake.Saved(fake.AKey, "wt:gone"),
			restored:  []string{"/w/a"},
			refreshed: []string{fake.AKey, "wt:gone"},
			states:    []string{"wt:a=ready:", "wt:gone=ready:"},
		},
		{
			name:      "a refresh failure is logged and the folders still become ready",
			key:       fake.CKey,
			state:     fake.Saved(fake.CKey),
			faults:    map[string]error{"refresh": fake.ErrBoom},
			restored:  []string{"/w/c"},
			refreshed: []string{fake.CKey},
			states:    []string{"wt:c=ready:"},
			warned:    true,
		},
		{
			name:     "a restore failure leaves the folders failed",
			key:      fake.CKey,
			state:    fake.Saved(fake.CKey),
			faults:   map[string]error{"restore:/w/c": fake.ErrBoom},
			failed:   true,
			restored: []string{"/w/c"},
		},
		{name: "a state that is not JSON", key: fake.CKey, state: "{", failed: true},
		{name: "folders that cannot be listed", key: fake.CKey, faults: map[string]error{"list": fake.ErrBoom}, failed: true},
		{
			name:      "folders that cannot be marked ready",
			key:       fake.CKey,
			state:     fake.Saved(fake.CKey),
			faults:    map[string]error{"state:ready": fake.ErrBoom},
			failed:    true,
			restored:  []string{"/w/c"},
			refreshed: []string{fake.CKey},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
