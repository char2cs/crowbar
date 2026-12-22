package placement

import "context"

type Owner interface {
	Owner(
		ctx context.Context,
		folderID string,
	) (
		string,
		error,
	)
}
