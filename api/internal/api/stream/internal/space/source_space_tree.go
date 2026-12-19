package space

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/read"
)

type Tree interface {
	Tree(
		ctx context.Context,
		space string,
	) (
		snapshot read.Snapshot,
		err error,
	)
}
