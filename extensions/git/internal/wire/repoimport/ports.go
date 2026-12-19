package repoimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	hostfs "github.com/char2cs/crowbar/extensions/git/internal/host/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/repoimport/internal/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/repoimport/internal/space"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/repoimport/internal/thread"
)

type Ports struct {
	Spaces     space.Spaces
	Listing    store.Listing
	Upserts    store.Upserts
	Allocator  repoimport.Allocator
	Icons      repoimport.Icons
	Threads    thread.Threads
	Git        repo.Runner
	Worktrees  repo.Lister
	Branches   repoimport.Branches
	Checkouts  repoimport.Checkouts
	Forge      repoimport.Forge
	Avatars    repoimport.Avatars
	Files      hostfs.Files
	Locks      repoimport.Locks
	Reconciler repoimport.Reconciler
	Logger     repoimport.Logger
}
