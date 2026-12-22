package space

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/reading"
)

type Tree interface {
	Tree(
		ctx context.Context,
		space string,
	) (
		snapshot reading.Snapshot,
		err error,
	)
}
