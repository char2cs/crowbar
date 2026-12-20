package stream

import (
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/doc"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/file"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/lsp"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/operation"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/roster"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/space"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/viewer"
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
	FileRoots        file.Roots
	DocumentAdmitter doc.Admitter
	Diagnostics      lsp.Diagnostics
	Threads          usecase.Usecase
}
