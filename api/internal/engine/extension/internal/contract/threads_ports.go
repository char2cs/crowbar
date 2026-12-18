package contract

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/thread"
)

type ThreadsPorts struct {
	Lister    folder.FolderLister
	Reader    thread.ThreadReader
	Creator   thread.ThreadCreator
	Poster    thread.ThreadPoster
	Mover     thread.ThreadMover
	Deleter   thread.ThreadDeleter
	Call      WritesSource
	Creations ThreadsCreations
	Chain     ThreadsChain
	Handoffs  ThreadsHandoffs
}
