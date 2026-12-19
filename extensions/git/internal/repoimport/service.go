package repoimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/adopt"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/emblem"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/guard"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/locate"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/mint"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/rename"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/setup"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/stamp"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/swap"
)

type Service interface {
	Actions() map[string]route.ActionFunc
}

type service struct {
	adder   adopt.Adder
	renamer rename.Renamer
	changer swap.IconChanger
}

func New(deps setup.Deps) Service {
	lookup := setup.NewLookup(deps.Listing)
	creator := mint.New(deps.Spaces, lookup, deps.Threads, deps.Upserts)
	locator := locate.New(lookup)
	sources := []emblem.ImageSource{setup.LogoSource(deps.Files), deps.Avatars.OwnerImage}
	marker := stamp.New(sources, deps.Icons, deps.Logger, creator)
	protector := guard.New(
		deps.Listing,
		deps.Logger,
		deps.Locks,
		guard.NewSelector(deps.Forge, deps.Repos, deps.Branches),
		guard.NewSpecs(deps.Allocator, deps.Checkouts),
		creator,
	)
	finisher := adopt.NewFinisher(creator, marker, protector, deps.Reconciler)
	return &service{
		adder:   adopt.New(deps.Spaces, deps.Repos, lookup, creator, finisher),
		renamer: rename.New(locator, creator),
		changer: swap.New(deps.Avatars, deps.Icons, locator, creator),
	}
}
