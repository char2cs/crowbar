package file

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/fileview"
)

type Viewer interface {
	Tree(
		ctx context.Context,
		id string,
		dir string,
	) (
		nodes []fileview.Node,
		err error,
	)
	Watch(
		ctx context.Context,
		id string,
		key string,
	) error
	Unwatch(
		key string,
	)
}
