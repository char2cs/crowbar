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
	State     string
	Faults    map[string]error
	Failed    bool
	Restored  []string
	Refreshed []string
	States    []string
	warned    bool
}

func (tc retryCase) run(t *testing.T) {
	w := fake.NewWorld()
	for name, fault := range tc.Faults {
		w.Fail(name, fault)
	}
	err := w.Retrier().Retry(retry.Request{Space: fake.Space, Key: tc.key, RetryState: tc.State})
	if (err != nil) != tc.Failed {
		t.Fatalf("err = %v, want failure %v", err, tc.Failed)
	}
	if !slices.Equal(w.Restored(), tc.Restored) {
		t.Fatalf("restored = %v, want %v", w.Restored(), tc.Restored)
	}
	if !slices.Equal(w.Refreshed(), tc.Refreshed) {
		t.Fatalf("refreshed = %v, want %v", w.Refreshed(), tc.Refreshed)
	}
	if !slices.Equal(w.States(), tc.States) {
		t.Fatalf("states = %v, want %v", w.States(), tc.States)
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
			State:     fake.Saved(fake.AKey, fake.RepoKey),
			Restored:  []string{"/w/a", "/r"},
			Refreshed: []string{fake.AKey, fake.RepoKey},
			States:    []string{"wt:a=ready:", "repo:/r=ready:"},
		},
		{
			name:      "restores the moved folder of a lapsed reparent",
			key:       fake.CKey,
			State:     fake.Saved(fake.CKey),
			Restored:  []string{"/w/c"},
			Refreshed: []string{fake.CKey},
			States:    []string{"wt:c=ready:"},
		},
		{
			name:      "falls back to the retried folder when no state was saved",
			key:       fake.CKey,
			Restored:  []string{"/w/c"},
			Refreshed: []string{fake.CKey},
			States:    []string{"wt:c=ready:"},
		},
		{
			name:      "skips the restore of a folder that is gone",
			key:       fake.AKey,
			State:     fake.Saved(fake.AKey, "wt:gone"),
			Restored:  []string{"/w/a"},
			Refreshed: []string{fake.AKey, "wt:gone"},
			States:    []string{"wt:a=ready:", "wt:gone=ready:"},
		},
		{
			name:      "a refresh failure is logged and the folders still become ready",
			key:       fake.CKey,
			State:     fake.Saved(fake.CKey),
			Faults:    map[string]error{"refresh": fake.ErrBoom},
			Restored:  []string{"/w/c"},
			Refreshed: []string{fake.CKey},
			States:    []string{"wt:c=ready:"},
			warned:    true,
		},
		{
			name:     "a restore failure leaves the folders failed",
			key:      fake.CKey,
			State:    fake.Saved(fake.CKey),
			Faults:   map[string]error{"restore:/w/c": fake.ErrBoom},
			Failed:   true,
			Restored: []string{"/w/c"},
		},
		{name: "a state that is not JSON", key: fake.CKey, State: "{", Failed: true},
		{name: "folders that cannot be listed", key: fake.CKey, Faults: map[string]error{"list": fake.ErrBoom}, Failed: true},
		{
			name:      "folders that cannot be marked ready",
			key:       fake.CKey,
			State:     fake.Saved(fake.CKey),
			Faults:    map[string]error{"state:ready": fake.ErrBoom},
			Failed:    true,
			Restored:  []string{"/w/c"},
			Refreshed: []string{fake.CKey},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
