package document

import "context"

type Constraints interface {
	Constraints(
		ctx context.Context,
		extension string,
		folderKey string,
	) (
		rules []Rule,
		err error,
	)
}
