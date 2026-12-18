package discard_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/discard"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

type removeActionCase struct {
	name      string
	id        string
	consent   invocation.Consent
	wantErr   bool
	wantCalls []string
}

func (tc removeActionCase) run(t *testing.T) {
	w := newWorld()
	atRisk(w)
	_, err := invoke(t, w, tc.id, invocation.Call{FolderKey: repoKey, Consent: tc.consent}, ``)
	if (err != nil) != tc.wantErr {
		t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
	}
	for _, want := range tc.wantCalls {
		if !slices.Contains(w.calls, want) {
			t.Fatalf("calls %v lack %q", w.calls, want)
		}
	}
}

func TestRemoveActionsPassTheConsentThrough(t *testing.T) {
	cases := []removeActionCase{
		{name: "remove under keep refuses work at risk", id: discard.ActionRemove, consent: invocation.ConsentKeep, wantErr: true},
		{name: "remove-done under keep refuses work at risk", id: discard.ActionRemoveDone, consent: invocation.ConsentKeep, wantErr: true},
		{
			name:      "remove-done with delete anyway removes the repo",
			id:        discard.ActionRemoveDone,
			consent:   invocation.ConsentDiscard,
			wantCalls: []string{"folder.remove repo:/r"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
