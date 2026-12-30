package row

import "context"

type Lookup interface {
	RowSpace(
		ctx context.Context,
		folderID string,
	) (
		string,
		error,
	)
}
