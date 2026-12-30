package row

import "context"

type Rows interface {
	RowSpace(
		ctx context.Context,
		folderID string,
	) (
		string,
		error,
	)
}
