package scope

const (
	SpaceParam  = "id"
	ThreadParam = "threadId"

	Threads = "/spaces/:id/threads"
	Thread  = Threads + "/:threadId"
)
