package setup

import (
	domainstore "github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/emblem"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/locale"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/store"
)

type Deps struct {
	Spaces     locale.Spaces
	Listing    domainstore.Listing
	Upserts    domainstore.Upserts
	Allocator  port.Allocator
	Icons      emblem.Icons
	Threads    store.Threads
	Repos      store.Repos
	Branches   port.Branches
	Checkouts  port.Checkouts
	Forge      port.Forge
	Avatars    port.Avatars
	Files      port.Files
	Locks      store.Locks
	Reconciler store.Reconciler
	Logger     store.Logger
}
