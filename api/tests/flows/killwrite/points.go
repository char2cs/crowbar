package killwrite

const (
	PointNewThread      = "new thread"
	PointNewOwnedThread = "new thread, owner upsert to move"
	PointDeletePending  = "delete of a pending thread, delete to cancel"
	PointBranchOut      = "branch-out"
	PointThreadMove     = "thread move"
	PointDeleteSpace    = "Delete Space"
	PointDeleteRepo     = "Delete Repo"
	PointDiscard        = "Discard"
	PointMigrate        = "migrate"
	PointInstall        = "install"
	PointUpdate         = "update"
	PointDisable        = "disable"
	PointUninstall      = "uninstall"
)

func Points(
	config Config,
) []Point {
	return []Point{
		newThread(),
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

func anyState(
	_ Scenario,
	_ Snapshot,
) error {
	return nil
}
