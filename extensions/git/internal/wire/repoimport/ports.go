package repoimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	entry "github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"
	emblem "github.com/char2cs/crowbar/extensions/git/internal/repoimport/emblem"
	port "github.com/char2cs/crowbar/extensions/git/internal/repoimport/port"
	repoimportstore "github.com/char2cs/crowbar/extensions/git/internal/repoimport/store"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/repoimport/internal/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/repoimport/internal/space"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/repoimport/internal/thread"
)

type Ports struct {
	Spaces     space.Source
	Listing    store.Listing
	Upserts    store.Upserts
	Allocator  port.Allocator
	Icons      emblem.Icons
	Threads    thread.Source
	Git        repo.Runner
	Worktrees  repo.Lister
	Branches   port.Branches
	Checkouts  port.Checkouts
	Forge      port.Forge
	Avatars    port.Avatars
	Files      entry.Files
	Locks      repoimportstore.Locks
	Rows       repoimportstore.Rows
	Reconciler repoimportstore.Reconciler
	Logger     repoimportstore.Logger
}
