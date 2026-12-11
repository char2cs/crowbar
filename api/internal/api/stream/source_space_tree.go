package stream

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/usecase/folder"
)

type SourceSpaceTree interface {
	Tree(
		ctx context.Context,
		space string,
	) (
		snapshot folder.Snapshot,
		err error,
	)
}
