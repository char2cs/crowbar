package claim

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Keys interface {
	Thread(
		owner extension.ID,
		key string,
	) string
	Start(
		ctx context.Context,
		owner extension.ID,
		key string,
		begin func(ctx context.Context, threadID string) error,
	) error
	Cancel(
		ctx context.Context,
		owner extension.ID,
		key string,
	) error
}
