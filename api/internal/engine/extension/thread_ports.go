package extension

import "github.com/char2cs/crowbar/api/internal/engine/extension/port"

type ThreadPorts struct {
	Reader  port.ThreadReader
	Creator port.ThreadCreator
	Poster  port.ThreadPoster
	Mover   port.ThreadMover
	Deleter port.ThreadDeleter
}
