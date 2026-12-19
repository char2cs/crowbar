package setup_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/setup"
)

type listingStub struct {
	listed []folder.Stored
	err    error
}

func (l listingStub) List(string) (
	stored []folder.Stored,
	err error,
) {
	return l.listed, l.err
}

func TestSessionStored(t *testing.T) {
	boom := errors.New("boom")
	listed := []folder.Stored{{ID: "a", Spec: folder.Spec{Key: "repo:/a"}}, {ID: "b", Spec: folder.Spec{Key: "repo:/b"}}}
	cases := []struct {
		name      string
		listing   listingStub
		key       string
		wantID    string
		wantFound bool
		wantErr   error
	}{
		{name: "found", listing: listingStub{listed: listed}, key: "repo:/b", wantID: "b", wantFound: true},
		{name: "missing", listing: listingStub{listed: listed}, key: "repo:/c"},
		{name: "listing fails", listing: listingStub{err: boom}, key: "repo:/a", wantErr: boom},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			session := setup.NewSession(setup.Deps{Listing: tc.listing})
			stored, found, err := session.Stored("space-1", tc.key)
			if !errors.Is(err, tc.wantErr) || found != tc.wantFound || stored.ID != tc.wantID {
				t.Fatalf("stored = %+v found = %v err = %v", stored, found, err)
			}
		})
	}
}
