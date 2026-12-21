package queue

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Requests interface {
	Queue(
		ctx context.Context,
		path string,
	) (
		queued Package,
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
