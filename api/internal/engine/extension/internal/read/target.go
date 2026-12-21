package read

import (
	"context"
)

type Target interface {
	Advance(
		space string,
	) uint64
	CloseSpace(
		ctx context.Context,
		space string,
	) error
	DeleteTarget(
		ctx context.Context,
		space string,
		kind string,
		id string,
	) error
}
