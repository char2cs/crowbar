package record_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
	"github.com/char2cs/crowbar/extensions/git/tests/lockhost"
)

type overrideCase struct {
	name       string
	steps      []func(lock.Service) error
	wantStored string
}

func (c overrideCase) run(t *testing.T) {
	r := lockhost.New(t)
	for _, step := range c.steps {
		assertion.RequireNoError(t, step(r.Service()))
	}
	assertion.RequireEqual(t, r.Stored(), c.wantStored)
}

func TestRecordKeepsTheTriStateOverride(t *testing.T) {
	cases := []overrideCase{
		{name: "never chosen", steps: nil, wantStored: ""},
		{name: "locked", steps: []func(lock.Service) error{lockhost.Protect}, wantStored: `{"lockOverride":true}`},
		{name: "unlocked", steps: []func(lock.Service) error{lockhost.Unlock}, wantStored: `{"lockOverride":false}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
