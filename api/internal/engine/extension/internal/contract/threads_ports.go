package contract

import "github.com/char2cs/crowbar/api/internal/engine/extension/port"

type ThreadsPorts struct {
	Lister    port.FolderLister
	Reader    port.ThreadReader
	Creator   port.ThreadCreator
	Poster    port.ThreadPoster
	Mover     port.ThreadMover
	Deleter   port.ThreadDeleter
	Call      WritesSource
	Creations ThreadsCreations
	Chain     ThreadsChain
	Handoffs  ThreadsHandoffs
}
