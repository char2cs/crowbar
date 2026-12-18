package swapdep

import (
	"context"
)

type SwitchSurface interface {
	Move(
		ctx context.Context,
		threadID string,
		surface string,
	) error
}
