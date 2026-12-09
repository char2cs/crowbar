package provision

type Deps struct {
	Git          Git
	Worktrees    Worktrees
	ParentStarts ParentStarts
	Keys         Keys
	Listing      Listing
	Upserts      Upserts
	Allocator    Allocator
	Operations   Operations
	Importer     Importer
	Names        Names
	Logger       Logger
}
