package discard_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

type retryActionCase struct {
	name      string
	call      invocation.Call
	values    string
	wantKind  problem.ErrorKind
	wantCalls []string
}

func (tc retryActionCase) run(t *testing.T) {
	w := newWorld()
	atRisk(w)
	tc.call.SpaceID = space
	_, err := w.service().Retry(tc.call, tc.values)
	if tc.wantKind == "" && err != nil {
		t.Fatalf("unexpected %v", err)
	}
	if tc.wantKind != "" {
		requireKind(t, err, tc.wantKind)
	}
	for _, want := range tc.wantCalls {
		if !slices.Contains(w.calls, want) {
			t.Fatalf("calls %v lack %q", w.calls, want)
		}
	}
}

func TestRetryDiscardsTheFolderTheRetryNamesWithoutCheckingAgain(t *testing.T) {
	cases := []retryActionCase{
		{
			name:      "a checked state removes the retried folder",
			call:      invocation.Call{RetryOf: aKey, Consent: invocation.ConsentKeep, RetryState: checkedJSON},
			values:    `{}`,
			wantCalls: []string{"folder.remove wt:a"},
		},
		{
			name:      "the branch choice survives the retry",
			call:      invocation.Call{RetryOf: aKey, RetryState: checkedJSON},
			values:    `{"dropBranch":true}`,
			wantCalls: []string{"folder.remove wt:a", "git /r branch -D feat/a"},
		},
		{
			name:     "a retry without a folder is invalid",
			call:     invocation.Call{RetryState: checkedJSON},
			wantKind: problem.KindInvalid,
		},
		{
			name:     "unreadable values are invalid",
			call:     invocation.Call{RetryOf: aKey, RetryState: checkedJSON},
			values:   "{",
			wantKind: problem.KindInvalid,
		},
		{
			name:     "an unchecked state still refuses work at risk",
			call:     invocation.Call{RetryOf: aKey, Consent: invocation.ConsentKeep},
			values:   `{}`,
			wantKind: problem.KindRefused,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
