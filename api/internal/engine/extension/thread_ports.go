package extension

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/thread"
)

type ThreadPorts struct {
	Reader  thread.Reader
	Creator thread.Creator
	Poster  thread.Poster
	Mover   thread.Mover
	Deleter thread.Deleter
}
