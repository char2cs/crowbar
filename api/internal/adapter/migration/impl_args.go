package migration

type ImplArgs struct {
	Spaces  SpaceDestination
	Folders FolderDestination
	Threads ThreadDestination
	Pending PendingDestination
	Drop    DropDestination
	Handoff HandoffStore
	Moves   MoveThreads
	Clock   PendingClock
}
