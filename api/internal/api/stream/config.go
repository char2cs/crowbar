package stream

import (
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/presence/viewer"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/doc"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/file"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/location"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/lsp"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/operation"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/roster"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/space"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/thread"
)

type Config struct {
	Bus              Bus
	Runs             viewer.Runs
	Tree             space.Tree
	ExtensionThreads space.Threads
	OperationLister  operation.Lister
	OperationReader  operation.Reader
	SpaceLister      roster.Lister
	ThreadDirs       location.Threads
	SpaceRoots       location.Spaces
	ThreadFiles      file.Viewer
	SpaceFiles       file.Viewer
	DocumentAdmitter doc.Admitter
	DocumentWatcher  doc.Watcher
	Diagnostics      lsp.Diagnostics
	Threads          usecase.Usecase
}
