package threadview

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
)

type ThreadState = threadview.State

const (
	ThreadPending = threadview.Pending
	ThreadReady   = threadview.Ready
	ThreadRunning = threadview.Running
	ThreadFailed  = threadview.Failed
)
