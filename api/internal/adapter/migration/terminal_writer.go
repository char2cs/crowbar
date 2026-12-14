package migration

import (
	"context"
	"io"
)

type TerminalWriter interface {
	PutSession(ctx context.Context, record TerminalRecord) error
	io.Closer
}
