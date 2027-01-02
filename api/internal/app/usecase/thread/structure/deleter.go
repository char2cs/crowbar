package structure

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
)

type Deleter interface {
	Thread(
		ctx context.Context,
		req structure.DeleteRequest,
	) (
		[]string,
		error,
	)
}
