package folderplan

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder/intake"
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
	Close() error
}
