package pending

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder/intake"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

type Session = interface {
	PutFolder(
		ctx context.Context,
		write intake.Write,
	) error
	MintThread(
		ctx context.Context,
		thread intake.Minted,
	) error
	PutOperation(
		ctx context.Context,
		op operation.Operation,
	) error
	Close() error
}
