package repoimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/emblem"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/locale"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/setup"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/store"
)

type (
	Deps       = setup.Deps
	Allocator  = port.Allocator
	Avatars    = port.Avatars
	Branches   = port.Branches
	Checkouts  = port.Checkouts
	Files      = port.Files
	Forge      = port.Forge
	Icons      = emblem.Icons
	Space      = locale.Space
	Locks      = store.Locks
	Logger     = store.Logger
	Reconciler = store.Reconciler
)
