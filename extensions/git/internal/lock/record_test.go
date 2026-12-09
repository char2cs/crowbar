package lock_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

type overrideCase struct {
	name       string
	steps      []func(*lock.Service) error
	wantStored string
}

func (c overrideCase) run(t *testing.T) {
	r := newRig(t)
	for _, step := range c.steps {
		requireNoError(t, step(r.service))
	}
	requireEqual(t, r.stored(), c.wantStored)
}

func TestRecordKeepsTheTriStateOverride(t *testing.T) {
	cases := []overrideCase{
		{name: "never chosen", steps: nil, wantStored: ""},
		{name: "locked", steps: []func(*lock.Service) error{protect}, wantStored: `{"lockOverride":true}`},
		{name: "unlocked", steps: []func(*lock.Service) error{unlock}, wantStored: `{"lockOverride":false}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
