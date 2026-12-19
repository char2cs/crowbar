package repoimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	hostfs "github.com/char2cs/crowbar/extensions/git/internal/host/fs"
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
	Files      hostfs.Files
	Locks      store.Locks
	Reconciler store.Reconciler
	Logger     store.Logger
}
