package writing

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type Creates interface {
	Create(
		ctx context.Context,
		req structure.CreateRequest,
	) (
		tree tree.Tree,
		err error,
	)
}
