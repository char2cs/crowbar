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
	ShownFolder(
		ctx context.Context,
		space string,
		id string,
	) (
		shown structure.ReadFolder,
		found bool,
		err error,
	)
	ShownThread(
		ctx context.Context,
		space string,
		id string,
	) (
		shown structure.ReadThread,
		found bool,
		err error,
	)
}
