package folderport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
)

type Call interface {
	Writes(
		ctx context.Context,
	) *keyed.Writes

	OpenOperation(
		ctx context.Context,
	) (
		id string,
	)

	InPrepare(
		ctx context.Context,
	) bool
}
