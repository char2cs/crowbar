package search

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model"
)

type Access interface {
	Search(
		ctx context.Context,
		threadID string,
		req model.SearchRequestView,
	) (
		results []model.SearchResultView,
		truncated bool,
		err error,
	)
	Replace(
		ctx context.Context,
		threadID string,
		req model.ReplaceRequestView,
	) error
}
