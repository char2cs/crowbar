package row_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/rig"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/rig/script"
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
		r := rig.New(t)
		r.Listing = script.Listing{Stored: refreshable(), Failure: tc.listFailure}
		r.Refresher.Failure = tc.refreshFail
		err := r.Deps().Chips.Refresh(rig.SpaceID, tc.key)
		rig.RequireEqual(t, err != nil, tc.wantErr)
		rig.RequireEqual(t, len(r.Refresher.Keys), len(tc.want))
		requireKeys(t, r.Refresher.Keys, tc.want)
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
		rig.RequireEqual(t, got[index], key)
	}
}

func TestChipsRefreshRefreshesTheNamedFolder(t *testing.T) {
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
