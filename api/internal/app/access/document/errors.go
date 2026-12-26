package document

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrHostNeedsLocalTransport = problem.New(problem.HostDocumentRequiresLocalTransport,
		"a host document is served only over the local socket")
	ErrDaemonState = problem.New(problem.DaemonStateDocument,
		"the daemon's own state cannot be opened as a document")
)
