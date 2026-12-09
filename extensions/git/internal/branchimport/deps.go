package branchimport

import "github.com/char2cs/crowbar/extensions/git/internal/folder"

type Deps struct {
	Listing    folder.Listing
	Upserts    folder.Upserts
	Allocator  Allocator
	Threads    Threads
	Operations Operations
	Checkouts  Checkouts
	Holders    Holders
	Tips       Tips
	Detacher   Detacher
	Remotes    Remotes
	Forge      Forge
	Defaults   Defaults
	Locks      Locks
	Actions    Actions
	Logger     Logger
}
