package writer

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/intake"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type spaceSession = interface {
	PutSpace(
		ctx context.Context,
		s space.Space,
	) error
	PutFolder(
		ctx context.Context,
		f folder.Folder,
	) error
	Close() error
}

type folderSession = interface {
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

type pendingSession = interface {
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

type threadSession = interface {
	PutThread(
		ctx context.Context,
		write intake.ThreadWrite,
	) error
	Close() error
}
