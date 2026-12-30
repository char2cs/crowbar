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

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/net/internal/guard"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/fetch"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
)

const pieceSize = 32 << 10

type exchange struct {
	client *http.Client
	clock  clock.Source
	log    *slog.Logger
}

func (f *exchange) Fetch(
	ctx context.Context,
	req fetch.Request,
) (
	res fetch.Response,
	err error,
) {
	target, err := resolve(req.URL, req.Hosts)
	if err != nil {
		return fetch.Response{}, err
	}
	res, err = f.send(ctx, req, target)
	f.note(ctx, req, target, res.Status)
	return res, err
}

func (f *exchange) note(
	ctx context.Context,
	req fetch.Request,
	target *url.URL,
	status int,
) {
	f.log.InfoContext(ctx, "net.fetch",
		slog.String("method", req.Method),
		slog.String("host", target.Hostname()),
		slog.String("path", target.Path),
		slog.Int("status", status),
	)
}

func (f *exchange) Stream(
	ctx context.Context,
	request fetch.Request,
	body io.Writer,
) (
	status int,
	err error,
) {
	target, err := resolve(request.URL, request.Hosts)
	if err != nil {
		return 0, err
	}
	reply, err := f.ask(ctx, request, target)
	if err != nil {
		return 0, err
	}
	defer func() { err = errors.Join(err, reply.Body.Close()) }()
	f.note(ctx, request, target, reply.StatusCode)
	return reply.StatusCode, carry(ctx, body, reply.Body)
}

func (f *exchange) send(
	ctx context.Context,
	req fetch.Request,
	target *url.URL,
) (
	res fetch.Response,
	err error,
) {
	limit, err := deadline(req.Timeout)
	if err != nil {
		return fetch.Response{}, err
	}
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	expiry := f.clock.AfterFunc(limit, func() { cancel(context.DeadlineExceeded) })
	defer expiry.Stop()
	reply, err := f.ask(ctx, req, target)
	if err != nil {
		return fetch.Response{}, err
	}
	defer func() { err = errors.Join(err, reply.Body.Close()) }()
	return read(ctx, reply)
}

func (f *exchange) ask(
	ctx context.Context,
	req fetch.Request,
	target *url.URL,
) (
	reply *http.Response,
	err error,
) {
	if len(req.Body) > quota.FetchBodyMax {
		return nil, fault.Invalid{Reason: "request body too large"}
	}
	out, err := http.NewRequestWithContext(ctx, req.Method, target.String(), bytes.NewReader(req.Body))
	if err != nil {
		return nil, fault.Invalid{Reason: "malformed request"}
	}
	out.Header = req.Header.Clone()
	client := *f.client
	client.CheckRedirect = redirects{hosts: req.Hosts}.follow
	reply, err = client.Do(out)
	if err != nil {
		return nil, classify(ctx, err)
	}
	return reply, nil
}

func carry(
	ctx context.Context,
	to io.Writer,
	from io.Reader,
) (
	err error,
) {
	piece := make([]byte, pieceSize)
	for {
		size, read := from.Read(piece)
		if _, err = to.Write(piece[:size]); err != nil {
			return fmt.Errorf("net: keep the answer: %w", err)
		}
		if errors.Is(read, io.EOF) {
			return nil
		}
		if read != nil {
			return classify(ctx, read)
		}
	}
}

func read(
	ctx context.Context,
	reply *http.Response,
) (
	res fetch.Response,
	err error,
) {
	body, err := io.ReadAll(io.LimitReader(reply.Body, quota.FetchBodyMax+1))
	if err != nil {
		return fetch.Response{}, classify(ctx, err)
	}
	if len(body) > quota.FetchBodyMax {
		return fetch.Response{Status: reply.StatusCode}, fault.Invalid{Reason: "response body too large"}
	}
	return fetch.Response{Status: reply.StatusCode, Header: reply.Header, Body: body}, nil
}

func classify(
	ctx context.Context,
	err error,
) (
	classified error,
) {
	var invalid fault.Invalid
	switch {
	case errors.Is(context.Cause(ctx), context.DeadlineExceeded):
		return fault.ErrTimeout
	case errors.As(err, &invalid):
		return invalid
	case errors.Is(err, context.Canceled):
		return fmt.Errorf("net: fetch: %w", err)
	default:
		return fault.Unavailable{Reason: "request failed"}
	}
}

func New(
	transport *http.Transport,
	engine Engine,
	timer clock.Source,
	log *slog.Logger,
) (
	fetcher Fetcher,
) {
	return &exchange{client: &http.Client{Transport: guard.Guard(transport, engine)}, clock: timer, log: log}
}
