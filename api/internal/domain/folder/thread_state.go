package folder

type ThreadState string

const (
	ThreadPending ThreadState = "pending"
	ThreadReady   ThreadState = "ready"
	ThreadRunning ThreadState = "running"
	ThreadFailed  ThreadState = "failed"
)
