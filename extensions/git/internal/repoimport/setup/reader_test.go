package setup_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/setup"
)

type listingStub struct {
	listed []store.Entry
	err    error
}

func (l listingStub) List(string) (
	stored []store.Entry,
	err error,
) {
	return l.listed, l.err
}

type lookupStoredCase struct {
	name      string
	listing   listingStub
	key       string
	wantID    string
	wantFound bool
	wantErr   error
}

func (tc lookupStoredCase) run(t *testing.T) {
	stored, found, err := setup.NewLookup(tc.listing).Stored("space-1", tc.key)
	failed := !errors.Is(err, tc.wantErr) || found != tc.wantFound || stored.ID != tc.wantID
	if failed {
		t.Fatalf("stored = %+v found = %v err = %v", stored, found, err)
	}
}

func TestLookupStored(t *testing.T) {
	boom := errors.New("boom")
	listed := []store.Entry{{ID: "a", Spec: record.Spec{Key: "repo:/a"}}, {ID: "b", Spec: record.Spec{Key: "repo:/b"}}}
	cases := []lookupStoredCase{
		{name: "found", listing: listingStub{listed: listed}, key: "repo:/b", wantID: "b", wantFound: true},
		{name: "missing", listing: listingStub{listed: listed}, key: "repo:/c"},
		{name: "listing fails", listing: listingStub{err: boom}, key: "repo:/a", wantErr: boom},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
