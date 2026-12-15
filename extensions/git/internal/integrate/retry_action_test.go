package integrate_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

type retryActionCase struct {
	name     string
	call     guest.Call
	kind     guest.ErrorKind
	restored []string
}

func (tc retryActionCase) run(t *testing.T) {
	w := newWorld()
	_, retry := w.service().Actions()
	tc.call.SpaceID = space
	result, err := retry(tc.call, "")
	if tc.kind != "" {
		requireKind(t, err, tc.kind)
		return
	}
	if err != nil || result.Value != "" {
		t.Fatalf("result = %+v err = %v", result, err)
	}
	if !slices.Equal(w.restored, tc.restored) {
		t.Fatalf("restored = %v, want %v", w.restored, tc.restored)
	}
}

func TestRetryAction(t *testing.T) {
	cases := []retryActionCase{
		{
			name:     "restores the folders the operation saved",
			call:     guest.Call{RetryOf: aKey, RetryState: saved(aKey, repoKey)},
			restored: []string{"/w/a", "/r"},
		},
		{name: "needs the folder to repair", call: guest.Call{}, kind: guest.KindInvalid},
		{name: "a malformed retry state", call: guest.Call{RetryOf: aKey, RetryState: "x"}, kind: guest.KindFailed},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
