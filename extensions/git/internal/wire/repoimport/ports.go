package repoimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/host/fs"
	domainrepoimport "github.com/char2cs/crowbar/extensions/git/internal/repoimport"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/repoimport/internal/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/repoimport/internal/space"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/repoimport/internal/thread"
)

type Ports struct {
	Spaces     space.Spaces
	Listing    store.Listing
	Upserts    store.Upserts
	Allocator  domainrepoimport.Allocator
	Icons      domainrepoimport.Icons
	Threads    thread.Threads
	Git        repo.Runner
	Worktrees  repo.Lister
	Branches   domainrepoimport.Branches
	Checkouts  domainrepoimport.Checkouts
	Forge      domainrepoimport.Forge
	Avatars    domainrepoimport.Avatars
	Files      fs.Files
	Locks      domainrepoimport.Locks
	Reconciler domainrepoimport.Reconciler
	Logger     domainrepoimport.Logger
}
