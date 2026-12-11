package folder

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
)

type Creates interface {
	Create(
		ctx context.Context,
		req structure.CreateRequest,
	) (
		tree domainfolder.Tree,
		err error,
	)
}
