package creation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/request"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type Creator interface {
	Create(
		ctx context.Context,
		req request.Create,
	) (
		layout tree.Tree,
		err error,
	)
}
