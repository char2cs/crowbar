package search

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/searchview"
)

type Access interface {
	Search(
		ctx context.Context,
		threadID string,
		req searchview.RequestView,
	) (
		result searchview.ResultView,
		err error,
	)
	Replace(
		ctx context.Context,
		threadID string,
		req searchview.ReplaceRequestView,
	) error
}
