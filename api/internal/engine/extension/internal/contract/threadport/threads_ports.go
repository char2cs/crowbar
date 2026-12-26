package threadport

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/thread"
)

type ThreadsPorts struct {
	Lister    folder.Lister
	Reader    thread.Reader
	Creator   thread.Creator
	Poster    thread.Poster
	Mover     thread.Mover
	Deleter   thread.Deleter
	Call      keyed.WritesSource
	Creations ThreadsCreations
	Chain     ThreadsChain
	Handoffs  ThreadsHandoffs
}
