package branchout_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func TestNamesAreTrimmed(t *testing.T) {
	r := newRig(t)
	if _, err := r.service.BranchOut(r.call(), `{"name":"  fix-login "}`); err != nil {
		t.Fatalf("BranchOut: %v", err)
	}
	r.requireQueued("fix-login")
}

func TestMalformedArgumentsAreInvalid(t *testing.T) {
	tests := []string{`{"name":`, `[]`, `{"name":3}`}
	for _, args := range tests {
		t.Run(args, func(t *testing.T) {
			r := newRig(t)
			_, err := r.service.BranchOut(r.call(), args)
			requireKind(t, err, guest.KindInvalid)
			r.requireNothingQueued()
		})
	}
}

func TestSetBranchNameNeedsAName(t *testing.T) {
	tests := []string{``, `{}`, `{"name":"  "}`, `{`}
	for _, args := range tests {
		t.Run(args, func(t *testing.T) {
			r := newRig(t)
			key, _ := r.worktree()
			_, err := r.service.SetBranchName(r.callAt(key), args)
			requireKind(t, err, guest.KindInvalid)
		})
	}
}

func TestNameCodec(t *testing.T) {
	name, err := branchout.DecodeName(`{"name":"  fix-login "}`)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	requireEqual(t, name, "fix-login")
	for _, raw := range []string{`{"name":`, `[]`, `{"name":3}`} {
		_, err = branchout.DecodeName(raw)
		requireKind(t, err, guest.KindInvalid)
	}
}
