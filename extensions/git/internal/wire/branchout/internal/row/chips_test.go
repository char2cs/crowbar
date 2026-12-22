package row_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/row"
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
		refresher := &scriptedRefresher{failure: tc.refreshFail}
		chips := row.Chips{Listing: scriptedListing{stored: refreshable(), failure: tc.listFailure}, Refresher: refresher}
		err := chips.Refresh("space-1", tc.key)
		if (err != nil) != tc.wantErr {
			t.Fatalf("Refresh err = %v, want error %v", err, tc.wantErr)
		}
		if !slices.Equal(refresher.keys, tc.want) {
			t.Fatalf("refreshed = %v, want %v", refresher.keys, tc.want)
		}
	}
}

type scriptedListing struct {
	stored  []store.Entry
	failure error
}

func (s scriptedListing) List(string) (
	folders []store.Entry,
	err error,
) {
	return s.stored, s.failure
}

type scriptedRefresher struct {
	keys    []string
	failure error
}

func (r *scriptedRefresher) Refresh(
	_ string,
	stored ...store.Entry,
) error {
	for _, entry := range stored {
		r.keys = append(r.keys, entry.Spec.Key)
	}
	return r.failure
}

func refreshable() []store.Entry {
	return []store.Entry{{Spec: record.Spec{Key: "a"}}, {Spec: record.Spec{Key: "b"}}}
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
