package read

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/threadview"
)

type Read interface {
	Get(
		ctx context.Context,
		id string,
	) (
		view threadview.View,
		err error,
	)
	List(
		ctx context.Context,
		spaceID string,
	) (
		views []threadview.View,
		err error,
	)
	Snapshot(
		ctx context.Context,
		id string,
	) (
		view threadview.View,
		err error,
	)
}
