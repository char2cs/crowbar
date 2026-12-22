package legacy

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/terminal"
)

type dropSession = interface {
	PutOperation(
		ctx context.Context,
		op operation.Operation,
	) error
	DropLegacy(
		ctx context.Context,
	) error
	Close() error
}

type terminalWriter = interface {
	PutSession(
		ctx context.Context,
		record terminal.Record,
	) error
	Close() error
}
