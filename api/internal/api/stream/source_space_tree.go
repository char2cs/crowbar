package stream

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/read"
)

type SourceSpaceTree interface {
	Tree(
		ctx context.Context,
		space string,
	) (
		snapshot read.Snapshot,
		err error,
	)
}
