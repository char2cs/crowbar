package space

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/usecase/folder"
)

type Tree interface {
	Tree(
		ctx context.Context,
		space string,
	) (
		snapshot folder.Snapshot,
		err error,
	)
}
