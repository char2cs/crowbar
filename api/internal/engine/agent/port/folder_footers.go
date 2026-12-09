package port

import "context"

type FolderFooters interface {
	Declares(
		ctx context.Context,
		folderID string,
	) (
		bool,
		error,
	)
}
