package rowwork

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/folder/row"
)

type Source interface {
	WorkingFolders(
		ctx context.Context,
		space string,
	) (
		[]string,
		error,
	)
	Changed() <-chan row.Ref
}
