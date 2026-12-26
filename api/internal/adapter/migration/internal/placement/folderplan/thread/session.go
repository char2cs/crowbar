package thread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder/intake"
)

type Session = interface {
	PutThread(
		ctx context.Context,
		write intake.ThreadWrite,
	) error
	Close() error
}
