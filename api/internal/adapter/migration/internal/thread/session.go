package thread

import (
	"context"
	"io"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/threadplan"
)

type Session interface {
	PutThread(ctx context.Context, write threadplan.Write) error
	io.Closer
}
