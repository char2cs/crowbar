package migrate

type Deps struct {
	Handoff   Handoff
	Store     Store
	Threads   Threads
	Allocator Allocator
	Keys      Keys
	Notices   Notices
}
