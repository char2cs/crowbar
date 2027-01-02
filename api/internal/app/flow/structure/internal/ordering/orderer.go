package ordering

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/request"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type Orderer interface {
	ReorderFolder(
		ctx context.Context,
		req request.ReorderFolder,
	) (
		layout tree.Tree,
		err error,
	)
}
