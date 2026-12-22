package retry_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/tests/integration"
)

type retryActionCase struct {
	name     string
	call     invocation.Call
	Kind     problem.ErrorKind
	Restored []string
}

func (tc retryActionCase) run(t *testing.T) {
	w := integration.NewWorld()
	_, retry := w.Service().Actions()
	tc.call.SpaceID = integration.Space
	result, err := retry(tc.call, "")
	if tc.Kind != "" {
		integration.RequireKind(t, err, tc.Kind)
		return
	}
	if err != nil || result.Value != "" {
		t.Fatalf("result = %+v err = %v", result, err)
	}
	if !slices.Equal(w.Restored(), tc.Restored) {
		t.Fatalf("restored = %v, want %v", w.Restored(), tc.Restored)
	}
}

func TestRetryAction(t *testing.T) {
	cases := []retryActionCase{
		{
			name:     "restores the folders the operation saved",
			call:     invocation.Call{RetryOf: integration.AKey, RetryState: integration.Saved(integration.AKey, integration.RepoKey)},
			Restored: []string{"/w/a", "/r"},
		},
		{name: "needs the folder to repair", call: invocation.Call{}, Kind: problem.KindInvalid},
		{name: "a malformed retry state", call: invocation.Call{RetryOf: integration.AKey, RetryState: "x"}, Kind: problem.KindFailed},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
