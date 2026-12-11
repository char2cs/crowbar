package log

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/bus/port"
)

type Facts interface {
	Append(
		ctx context.Context,
		fact port.Fact,
	) error
	ReadFrom(
		ctx context.Context,
		source string,
		after int64,
		limit int,
	) (
		facts []port.Fact,
		err error,
	)
}
