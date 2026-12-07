package search

import (
	"context"

	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/search"
)

type Access interface {
	Search(
		ctx context.Context,
		threadID string,
		req workbench.SearchRequest,
	) (
		resp workbench.SearchResponse,
		err error,
	)
	Replace(
		ctx context.Context,
		threadID string,
		req workbench.ReplaceRequest,
	) error
}
