package thread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model"
)

type Reads interface {
	Get(
		ctx context.Context,
		id string,
	) (
		view model.ThreadView,
		err error,
	)
	List(
		ctx context.Context,
		spaceID string,
	) (
		views []model.ThreadView,
		err error,
	)
	Snapshot(
		ctx context.Context,
		id string,
	) (
		view model.ThreadView,
		err error,
	)
}
