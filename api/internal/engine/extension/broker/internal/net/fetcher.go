package net

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/fetch"
)

type Fetcher interface {
	Fetch(ctx context.Context, req fetch.Request) (res fetch.Response, err error)
}
