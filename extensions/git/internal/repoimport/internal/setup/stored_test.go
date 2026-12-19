package setup_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/setup"
)

type listingStub struct {
	listed []store.Stored
	err    error
}

func (l listingStub) List(string) (
	stored []store.Stored,
	err error,
) {
	return l.listed, l.err
}

func TestLookupStored(t *testing.T) {
	boom := errors.New("boom")
	listed := []store.Stored{{ID: "a", Spec: record.Spec{Key: "repo:/a"}}, {ID: "b", Spec: record.Spec{Key: "repo:/b"}}}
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
			stored, found, err := setup.NewLookup(tc.listing).Stored("space-1", tc.key)
			if !errors.Is(err, tc.wantErr) || found != tc.wantFound || stored.ID != tc.wantID {
				t.Fatalf("stored = %+v found = %v err = %v", stored, found, err)
			}
		})
	}
}
