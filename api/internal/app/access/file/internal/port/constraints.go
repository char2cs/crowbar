package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder/ignore"
)

type Constraints interface {
	Constraints(
		ctx context.Context,
		extension string,
		folderKey string,
	) (
		rules []ignore.Rule,
		err error,
	)
}
