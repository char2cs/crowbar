package repoimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/emblem"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/port"
	domainstore "github.com/char2cs/crowbar/extensions/git/internal/repoimport/store"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/repoimport/internal/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/repoimport/internal/space"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/repoimport/internal/thread"
)

type Ports struct {
	Spaces     space.Spaces
	Listing    store.Listing
	Upserts    store.Upserts
	Allocator  port.Allocator
	Icons      emblem.Icons
	Threads    thread.Threads
	Git        repo.Runner
	Worktrees  repo.Lister
	Branches   port.Branches
	Checkouts  port.Checkouts
	Forge      port.Forge
	Avatars    port.Avatars
	Files      fs.Files
	Locks      domainstore.Locks
	Reconciler domainstore.Reconciler
	Logger     domainstore.Logger
}
