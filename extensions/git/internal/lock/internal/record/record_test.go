package record_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/testutil"
)

type overrideCase struct {
	name       string
	steps      []func(*lock.Service) error
	wantStored string
}

func (c overrideCase) run(t *testing.T) {
	r := testutil.NewRig(t)
	for _, step := range c.steps {
		testutil.RequireNoError(t, step(r.Service))
	}
	testutil.RequireEqual(t, r.Stored(), c.wantStored)
}

func TestRecordKeepsTheTriStateOverride(t *testing.T) {
	cases := []overrideCase{
		{name: "never chosen", steps: nil, wantStored: ""},
		{name: "locked", steps: []func(*lock.Service) error{testutil.Protect}, wantStored: `{"lockOverride":true}`},
		{name: "unlocked", steps: []func(*lock.Service) error{testutil.Unlock}, wantStored: `{"lockOverride":false}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
