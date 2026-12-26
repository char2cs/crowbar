package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type PathDetachment interface {
	List(
		ctx context.Context,
	) (
		[]space.Space,
		error,
	)
	Tree(
		ctx context.Context,
		space string,
	) (
		folder.Snapshot,
		error,
	)
	Detach(
		ctx context.Context,
		space string,
		id string,
	) (
		tree.Tree,
		error,
	)
	Exists(
		path string,
	) (
		bool,
		error,
	)
}
