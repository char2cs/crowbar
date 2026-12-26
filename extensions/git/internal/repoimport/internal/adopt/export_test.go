package adopt_test

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/emblem"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/adopt"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/guard"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/mint"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/reject"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/stamp"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/locale"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/setup"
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

func newAdder(w *importworld.World) adopt.Adder {
	return adopt.New(w.SpaceSource(), w, w.Lookup(), newCreator(w), newFinisher(w), w)
}

func newCreator(w *importworld.World) mint.Creator {
	return mint.New(w.SpaceSource(), w.Lookup(), w.ThreadSource(), w)
}

func newFinisher(w *importworld.World) adopt.Finisher {
	creator := newCreator(w)
	sources := []emblem.ImageSource{setup.LogoSource(w), w.OwnerImage}
	protector := guard.New(w, w, w, w, guard.NewSelector(w, w, w), guard.NewSpecs(w, w), creator)
	return adopt.NewFinisher(creator, stamp.New(sources, w, w, creator), protector, w)
}

func addPath(
	w *importworld.World,
	path string,
) (
	key string,
	err error,
) {
	return newAdder(w).Add(locale.Request{Space: importworld.Space, Path: path})
}
