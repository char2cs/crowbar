package row_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

type refreshCase struct {
	name        string
	key         string
	listFailure error
	refreshFail error
	want        []string
	wantErr     bool
}

func (tc refreshCase) run() func(t *testing.T) {
	return func(t *testing.T) {
		r := newRig(t)
		r.listing = storedFolders{stored: refreshable(), failure: tc.listFailure}
		r.refresher.failure = tc.refreshFail
		err := r.deps().Refresher.Refresh(spaceID, tc.key)
		requireEqual(t, err != nil, tc.wantErr)
		requireEqual(t, len(r.refresher.keys), len(tc.want))
		requireKeys(t, r.refresher.keys, tc.want)
	}
}

func refreshable() []store.Stored {
	return []store.Stored{{Spec: record.Spec{Key: "a"}}, {Spec: record.Spec{Key: "b"}}}
}

func requireKeys(
	t *testing.T,
	got []string,
	want []string,
) {
	t.Helper()
	for index, key := range want {
		requireEqual(t, got[index], key)
	}
}

func TestRefresherRefreshesTheNamedFolder(t *testing.T) {
	boom := errors.New("boom")
	cases := []refreshCase{
		{"found", "b", nil, nil, []string{"b"}, false},
		{"unknown folder", "z", nil, nil, nil, false},
		{"list failure", "a", boom, nil, nil, true},
		{"refresh failure", "a", nil, boom, []string{"a"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run())
	}
}

type storedFolders struct {
	stored  []folder.Stored
	failure error
}

func (s storedFolders) List(string) (
	folders []folder.Stored,
	err error,
) {
	return s.stored, s.failure
}
