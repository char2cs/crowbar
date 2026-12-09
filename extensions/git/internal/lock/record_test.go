package lock_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

func TestRecordKeepsTheTriStateOverride(t *testing.T) {
	cases := []struct {
		name       string
		steps      []func(*lock.Service) error
		wantStored string
	}{
		{name: "never chosen", steps: nil, wantStored: ""},
		{name: "locked", steps: []func(*lock.Service) error{protect}, wantStored: `{"lockOverride":true}`},
		{name: "unlocked", steps: []func(*lock.Service) error{unlock}, wantStored: `{"lockOverride":false}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t)
			for _, step := range tc.steps {
				requireNoError(t, step(r.service))
			}
			requireEqual(t, r.stored(), tc.wantStored)
		})
	}
}
