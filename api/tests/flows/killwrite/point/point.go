package point

import (
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/world"
)

const (
	NewThread      = "new thread"
	RefusedThread  = "new thread, refused"
	NewOwnedThread = "new thread, owner upsert to move"
	DeletePending  = "delete of a pending thread, delete to cancel"
	BranchOut      = "branch-out"
	ThreadMove     = "thread move"
	DeleteSpace    = "Delete Space"
	DeleteRepo     = "Delete Repo"
	Discard        = "Discard"
	Migrate        = "migrate"
	Install        = "install"
	Update         = "update"
	Disable        = "disable"
	Uninstall      = "uninstall"
)

func All(
	config world.Config,
) []world.Point {
	return []world.Point{
		newThread(),
		refusedThread(),
		newOwnedThread(),
		deletePending(),
		branchOut(),
		threadMove(),
		deleteSpace(),
		deleteRepo(),
		discard(),
		migrate(config),
		install(config),
		update(config),
		disable(config),
		uninstall(config),
	}
}
