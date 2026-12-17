package search

import (
	"context"

	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/search"
)

type Engine interface {
	Search(
		ctx context.Context,
		root string,
		req workbench.Request,
		skipper workbench.Skipper,
	) (
		resp workbench.Response,
		err error,
	)
	Replace(
		ctx context.Context,
		root string,
		req workbench.ReplaceRequest,
		skipper workbench.Skipper,
	) error
}
