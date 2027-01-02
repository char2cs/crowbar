package removal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/request"
)

type Deleter interface {
	Folder(
		ctx context.Context,
		req request.Delete,
	) error
	Thread(
		ctx context.Context,
		req request.Delete,
	) (
		deleted []string,
		err error,
	)
}
