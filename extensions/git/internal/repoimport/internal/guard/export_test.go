package guard_test

import (
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/emblem"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/adopt"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/guard"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/mint"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/stamp"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/setup"
	"github.com/char2cs/crowbar/extensions/git/tests/importworld"
)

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
