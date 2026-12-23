package reading

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/folderview"
)

type Reader interface {
	Tree(
		ctx context.Context,
		space string,
	) (
		snapshot Snapshot,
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
	Icon(
		ctx context.Context,
		space string,
		id string,
	) (
		image []byte,
		err error,
	)
}
