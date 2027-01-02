package arrangement

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
)

type Deletes interface {
	Folder(
		ctx context.Context,
		req structure.DeleteRequest,
	) error
}
