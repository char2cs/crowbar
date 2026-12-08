package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/decoration"
)

type DecorationsStore interface {
	Get(
		ctx context.Context,
		key decoration.Key,
	) (
		items []decoration.Item,
		err error,
	)
	Set(
		ctx context.Context,
		key decoration.Key,
		items []decoration.Item,
	) error
	Clear(
		ctx context.Context,
		key decoration.Key,
	) error
}
