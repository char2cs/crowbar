package runtime

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/wacogo"
)

type ThreadState = wacogo.ThreadState

const (
	ThreadStatePending = wacogo.ThreadStatePending
	ThreadStateReady   = wacogo.ThreadStateReady
	ThreadStateRunning = wacogo.ThreadStateRunning
	ThreadStateFailed  = wacogo.ThreadStateFailed
)
