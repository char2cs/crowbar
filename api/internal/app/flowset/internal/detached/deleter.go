package detached

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
)

type Deleter interface {
	Folder(
		ctx context.Context,
		req structure.DeleteRequest,
	) error
	Thread(
		ctx context.Context,
		req structure.DeleteRequest,
	) (
		deleted []string,
		err error,
	)
}
