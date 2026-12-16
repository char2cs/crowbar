package domain

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrHostDocumentNeedsLocalTransport = problem.New(problem.HostDocumentRequiresLocalTransport,
	"a host document is served only over the local socket")

var ErrDaemonStateDocument = problem.New(problem.DaemonStateDocument,
	"the daemon's own state cannot be opened as a document")

type Document struct {
	DocumentRef
	FileContent
}
