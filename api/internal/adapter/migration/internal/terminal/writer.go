package terminal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/terminal"
)

type Writer = interface {
	PutSession(
		ctx context.Context,
		record terminal.Record,
	) error
	Close() error
}
