package queue

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Queueing interface {
	Queue(
		ctx context.Context,
		path string,
	) (
		queued Queued,
		err error,
	)
	RequestUninstall(
		id string,
		version string,
		digest string,
	) error
	Author(
		id extension.ID,
	) (
		author string,
		err error,
	)
}
