package space

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/folderview"
	"github.com/char2cs/crowbar/api/internal/app/usecase/folder/reading"
)

type Tree interface {
	Tree(
		ctx context.Context,
		space string,
	) (
		snapshot reading.Snapshot,
		err error,
	)
	ShownFolder(
		ctx context.Context,
		space string,
		id string,
	) (
		view folderview.View,
		found bool,
		err error,
	)
	ShownThread(
		ctx context.Context,
		space string,
		id string,
	) (
		view folderview.ThreadView,
		found bool,
		err error,
	)
}
