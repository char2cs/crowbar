package extension

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/thread"
)

type ThreadPorts struct {
	Reader  thread.ThreadReader
	Creator thread.ThreadCreator
	Poster  thread.ThreadPoster
	Mover   thread.ThreadMover
	Deleter thread.ThreadDeleter
}
