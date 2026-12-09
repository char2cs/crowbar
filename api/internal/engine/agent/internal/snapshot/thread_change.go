package snapshot

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"

type ThreadChange struct {
	ThreadID  string
	Record    thread.Record
	Version   int64
	Forgotten bool
}
