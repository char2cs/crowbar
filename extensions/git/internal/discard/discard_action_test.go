package discard_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

type discardActionCase struct {
	name      string
	id        string
	call      invocation.Call
	values    string
	wantCalls []string
	wantErr   bool
}

func (tc discardActionCase) run(t *testing.T) {
	w := newWorld()
	atRisk(w)
	tc.call.FolderKey = aKey
	_, err := invoke(t, w, tc.id, tc.call, tc.values)
	if (err != nil) != tc.wantErr {
		t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
	}
	for _, want := range tc.wantCalls {
		if !slices.Contains(w.calls, want) {
			t.Fatalf("calls %v lack %q", w.calls, want)
		}
	}
}

func TestDiscardActionsReachDiscardWithConsentRetryStateAndBranchChoice(t *testing.T) {
	cases := []discardActionCase{
		{
			name:    "the hold run refuses work at risk under keep",
			id:      discard.ActionDiscard,
			call:    invocation.Call{Consent: invocation.ConsentKeep},
			values:  `{}`,
			wantErr: true,
		},
		{
			name:      "delete anyway removes it and ticks the branch",
			id:        discard.ActionDiscardDone,
			call:      invocation.Call{Consent: invocation.ConsentDiscard},
			values:    `{"dropBranch":true}`,
			wantCalls: []string{"folder.remove wt:a", "git /r branch -D feat/a"},
		},
		{
			name:      "a checked retry state removes without checking again",
			id:        discard.ActionDiscard,
			call:      invocation.Call{Consent: invocation.ConsentKeep, RetryState: checkedJSON},
			wantCalls: []string{"folder.remove wt:a"},
		},
		{
			name:      "the owned folder wins over the call folder",
			id:        discard.ActionDiscardDone,
			call:      invocation.Call{Consent: invocation.ConsentDiscard, OwnedFolder: bKey},
			values:    `{}`,
			wantCalls: []string{"folder.remove wt:b"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
