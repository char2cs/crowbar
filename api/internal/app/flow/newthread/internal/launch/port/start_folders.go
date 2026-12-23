package port

import (
	"context"

	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type StartFolders interface {
	Folder(
		ctx context.Context,
		space string,
		id string,
	) (
		domainfolder.Folder,
		bool,
		error,
	)
	PlacedFolder(
		ctx context.Context,
		subject thread.ID,
	) (
		string,
		bool,
		error,
	)
}
