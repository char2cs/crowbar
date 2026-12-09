package folder

type Deps struct {
	Listing   Listing
	Upserts   Upserts
	Removals  Removals
	Patterns  Patterns
	Git       Git
	Locks     Locks
	Paths     Paths
	Files     Files
	Refresher Refresher
}
