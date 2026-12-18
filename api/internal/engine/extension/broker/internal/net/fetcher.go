package net

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"

	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

type Fetcher struct {
	client *http.Client
	log    *slog.Logger
}

func New(
	client *http.Client,
	log *slog.Logger,
) (
	fetcher *Fetcher,
) {
	return &Fetcher{client: client, log: log}
}

func (f *Fetcher) Fetch(
	ctx context.Context,
	req brokermodel.Request,
) (
	res brokermodel.Response,
	err error,
) {
	target, err := resolve(req.URL, req.Hosts)
	if err != nil {
		return brokermodel.Response{}, err
	}
	res, err = f.send(ctx, req, target)
	f.log.InfoContext(ctx, "net.fetch",
		slog.String("method", req.Method),
		slog.String("host", target.Hostname()),
		slog.String("path", target.Path),
		slog.Int("status", res.Status),
	)
	return res, err
}

func (f *Fetcher) send(
	ctx context.Context,
	req brokermodel.Request,
	target *url.URL,
) (
	res brokermodel.Response,
	err error,
) {
	if len(req.Body) > ceiling.FetchBodyMax {
		return brokermodel.Response{}, fault.Invalid{Reason: "request body too large"}
	}
	limit, err := deadline(req.Timeout)
	if err != nil {
		return brokermodel.Response{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	out, err := http.NewRequestWithContext(ctx, req.Method, target.String(), bytes.NewReader(req.Body))
	if err != nil {
		return brokermodel.Response{}, fault.Invalid{Reason: "malformed request"}
	}
	out.Header = req.Header.Clone()
	client := *f.client
	client.CheckRedirect = redirects{hosts: req.Hosts}.follow
	reply, err := client.Do(out)
	if err != nil {
		return brokermodel.Response{}, classify(ctx, err)
	}
	defer func() { err = errors.Join(err, reply.Body.Close()) }()
	return read(ctx, reply)
}

func read(
	ctx context.Context,
	reply *http.Response,
) (
	res brokermodel.Response,
	err error,
) {
	body, err := io.ReadAll(io.LimitReader(reply.Body, ceiling.FetchBodyMax+1))
	if err != nil {
		return brokermodel.Response{}, classify(ctx, err)
	}
	if len(body) > ceiling.FetchBodyMax {
		return brokermodel.Response{Status: reply.StatusCode}, fault.Invalid{Reason: "response body too large"}
	}
	return brokermodel.Response{Status: reply.StatusCode, Header: reply.Header, Body: body}, nil
}

func classify(
	ctx context.Context,
	err error,
) (
	classified error,
) {
	var invalid fault.Invalid
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return ceiling.ErrTimeout
	case errors.As(err, &invalid):
		return invalid
	case errors.Is(err, context.Canceled):
		return fmt.Errorf("net: fetch: %w", err)
	default:
		return fault.Unavailable{Reason: "request failed"}
	}
}
