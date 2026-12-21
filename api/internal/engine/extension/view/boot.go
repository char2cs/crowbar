package view

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

func Boot(
	boot func(ctx context.Context) (
		blamed []extension.ID,
		err error,
	),
) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		_, err := boot(ctx)
		return err
	}
}
