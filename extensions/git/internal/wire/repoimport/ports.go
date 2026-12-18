package repoimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/emblem"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/port"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/store"
)

type Ports struct {
	Spaces     Spaces
	Listing    folder.Listing
	Upserts    folder.Upserts
	Allocator  port.Allocator
	Icons      emblem.Icons
	Threads    Threads
	Git        Runner
	Worktrees  Lister
	Branches   port.Branches
	Checkouts  port.Checkouts
	Forge      port.Forge
	Avatars    port.Avatars
	Files      entry.Files
	Locks      store.Locks
	Reconciler store.Reconciler
	Logger     store.Logger
}
