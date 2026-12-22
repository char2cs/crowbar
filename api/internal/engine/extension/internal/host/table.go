package host

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/trace"
)

type Table interface {
	Ensure(
		id extension.ID,
		build func() (*Host, error),
	) (
		started *Host,
		err error,
	)

	Usage(
		id extension.ID,
	) (
		instances int,
		memory uint64,
	)

	Suspend(
		id extension.ID,
	) (
		resume func(),
		err error,
	)

	Take(
		id extension.ID,
	) (
		taken *Host,
		found bool,
	)

	TakeAll() (
		taken map[extension.ID]*Host,
	)

	FailCall(
		ctx context.Context,
		traceID trace.ID,
		reason string,
	) error
}
