package locate_test

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/locate"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/mint"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/reject"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/rename"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/swap"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
	"github.com/char2cs/crowbar/extensions/git/tests/importworld"
)

func RequireRefusal(
	t assertion.Reporter,
	err error,
	reason string,
) {
	t.Helper()
	var refused reject.RefusedError
	if !errors.As(err, &refused) {
		t.Fatalf("err = %v, want refusal %q", err, reason)
	}
	if refused.Reason != reason {
		t.Fatalf("reason = %q, want %q", refused.Reason, reason)
	}
}

func newRenamer(w *importworld.World) rename.Runner {
	return rename.New(locate.New(w.Lookup()), newCreator(w))
}

func newIconChanger(w *importworld.World) swap.IconChanger {
	return swap.New(w, w, locate.New(w.Lookup()), newCreator(w))
}

func newCreator(w *importworld.World) mint.Creator {
	return mint.New(w.SpaceSource(), w.Lookup(), w.ThreadSource(), w)
}
