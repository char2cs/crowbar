package repoimport

import "github.com/char2cs/crowbar/extensions/git/internal/folder"

type Deps struct {
	Spaces     Spaces
	Listing    folder.Listing
	Upserts    folder.Upserts
	Allocator  Allocator
	Icons      Icons
	Threads    Threads
	Repos      Repos
	Branches   Branches
	Checkouts  Checkouts
	Forge      Forge
	Avatars    Avatars
	Files      Files
	Locks      Locks
	Reconciler Reconciler
	Logger     Logger
}
