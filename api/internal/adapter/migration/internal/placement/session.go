package placement

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type Session = interface {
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
