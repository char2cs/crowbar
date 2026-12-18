package threadview

import "github.com/char2cs/crowbar/api/internal/domain/folder"

type ThreadState = folder.ThreadState

const (
	ThreadPending = folder.ThreadPending
	ThreadReady   = folder.ThreadReady
	ThreadRunning = folder.ThreadRunning
	ThreadFailed  = folder.ThreadFailed
)
