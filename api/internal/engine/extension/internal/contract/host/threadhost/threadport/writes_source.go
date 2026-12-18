package threadport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
)

type WritesSource interface {
	Writes(
		ctx context.Context,
	) *keyed.Writes
}
