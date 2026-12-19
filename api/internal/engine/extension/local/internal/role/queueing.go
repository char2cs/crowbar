package role

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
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
		id domain.ExtensionID,
	) (
		author string,
		err error,
	)
}
