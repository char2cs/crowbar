package net

import (
	"context"
	"io"
	"log/slog"
	"net/http"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/net/internal/guard"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/fetch"
)

type Streamer interface {
	Stream(ctx context.Context, request fetch.Request, body io.Writer) (status int, err error)
}

func NewStreamer(
	transport *http.Transport,
	engine Engine,
	log *slog.Logger,
) (
	streamer Streamer,
) {
	return &exchange{client: &http.Client{Transport: guard.Guard(transport, engine)}, log: log}
}
