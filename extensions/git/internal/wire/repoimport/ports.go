package repoimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	hostfs "github.com/char2cs/crowbar/extensions/git/internal/host/fs"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport"
)

type Ports struct {
	Spaces     Spaces
	Listing    store.Listing
	Upserts    store.Upserts
	Allocator  repoimport.Allocator
	Icons      repoimport.Icons
	Threads    Threads
	Git        Runner
	Worktrees  Lister
	Branches   repoimport.Branches
	Checkouts  repoimport.Checkouts
	Forge      repoimport.Forge
	Avatars    repoimport.Avatars
	Files      hostfs.Files
	Locks      repoimport.Locks
	Reconciler repoimport.Reconciler
	Logger     repoimport.Logger
}
