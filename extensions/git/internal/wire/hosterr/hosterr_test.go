package hosterr_test

import (
	"errors"
	"io/fs"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/hosterr"
)

type errorCase struct {
	name    string
	err     error
	missing bool
	denied  bool
	reason  string
}

func (tc errorCase) run(t *testing.T) {
	mapped := hosterr.Missing(tc.err)
	if errors.Is(mapped, fs.ErrNotExist) != tc.missing || (tc.err != nil && !errors.Is(mapped, tc.err)) {
		t.Fatalf("Missing(%v) = %v, missing want %v", tc.err, mapped, tc.missing)
	}
	reason, denied := hosterr.Denial(tc.err)
	if denied != tc.denied || reason != tc.reason {
		t.Fatalf("Denial(%v) = %q, %v", tc.err, reason, denied)
	}
}

func TestHostErrorsAreClassifiedByKind(t *testing.T) {
	cases := []errorCase{
		{name: "not found", err: guest.Error{Kind: guest.KindNotFound, Message: "gone"}, missing: true, reason: "gone"},
		{name: "needs approval", err: guest.Error{Kind: guest.KindNeedsApproval, Message: "ask"}, denied: true, reason: "ask"},
		{name: "refused", err: guest.Error{Kind: guest.KindRefused, Message: "no"}, denied: true, reason: "no"},
		{name: "other guest error", err: guest.Error{Kind: guest.KindFailed, Message: "x"}, reason: "x"},
		{name: "plain error", err: errors.New("boom")},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
