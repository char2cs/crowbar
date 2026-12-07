package setting

import (
	"context"
)

type Writer interface {
	Set(
		ctx context.Context,
		key string,
		space string,
		raw string,
	) error
	Reset(
		ctx context.Context,
		key string,
		space string,
	) error
}
