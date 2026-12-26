package view

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/admin"
)

func Boot(
	process admin.Process,
) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		_, err := process.Boot(ctx)
		return err
	}
}
