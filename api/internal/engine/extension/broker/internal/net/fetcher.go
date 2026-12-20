package net

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/fetch"
)

type Fetcher interface {
	Fetch(ctx context.Context, req fetch.Request) (res fetch.Response, err error)
}

func New(
	client *http.Client,
	log *slog.Logger,
) (
	fetcher Fetcher,
) {
	return &exchange{client: client, log: log}
}
