package reading

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
)

type Reads interface {
	Tree(
		ctx context.Context,
		space string,
	) (
		snapshot structure.ReadSnapshot,
		err error,
	)
}
