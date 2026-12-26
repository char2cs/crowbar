package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/search"
)

type Engine interface {
	Search(
		ctx context.Context,
		root string,
		req search.Request,
		skipper search.Skipper,
	) (
		resp search.Response,
		err error,
	)
	Replace(
		ctx context.Context,
		root string,
		req search.ReplaceRequest,
		skipper search.Skipper,
	) error
}
