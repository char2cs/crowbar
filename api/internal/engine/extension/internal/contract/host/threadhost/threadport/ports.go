package threadport

import "github.com/char2cs/crowbar/api/internal/engine/extension/port"

type Ports struct {
	Lister    port.FolderLister
	Reader    port.ThreadReader
	Creator   port.ThreadCreator
	Poster    port.ThreadPoster
	Mover     port.ThreadMover
	Deleter   port.ThreadDeleter
	Call      WritesSource
	Creations Creations
	Chain     Chain
	Handoffs  Handoffs
}
