package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
)

const (
	unreachableReason = "the Crowbar daemon accepted the connection but did not answer within %s"
	dialOperation     = "dial"
)

var (
	errNotRunning  = errors.New("crowbar daemon is not running")
	errUnreachable = errors.New("crowbar daemon unreachable")
)

func call[T any](
	ctx context.Context,
	deps ext,
	method string,
	path string,
	body any,
) (
	data T,
	err error,
) {
	var zero T
	raw, err := deps.send(ctx, method, path, body)
	if err != nil {
		return zero, err
	}
	var env envelope[T]
	if err = json.Unmarshal(raw, &env); err != nil {
		return zero, fmt.Errorf("daemon returned an unreadable response: %w", err)
	}
	if !env.Success {
		return zero, errors.New(env.Error)
	}
	return env.Data, nil
}

func (d ext) send(
	ctx context.Context,
	method string,
	path string,
	body any,
) (
	raw []byte,
	err error,
) {
	payload, err := encodeBody(body)
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(ctx, method, "http://unix"+path, payload)
	if err != nil {
		return nil, fmt.Errorf("ext: request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := d.client().Do(request)
	if err != nil {
		return nil, d.classify(err)
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	raw, err = io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("ext: read response: %w", err)
	}
	return raw, nil
}

func encodeBody(
	body any,
) (
	reader io.Reader,
	err error,
) {
	if body == nil {
		return http.NoBody, nil
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("ext: encode request: %w", err)
	}
	return bytes.NewReader(encoded), nil
}

func isNotRunning(
	err error,
) bool {
	return errors.Is(err, errNotRunning)
}

func (d ext) client() *http.Client {
	return &http.Client{
		Timeout: d.timeout,
		Transport: &http.Transport{
			DialContext: func(
				ctx context.Context,
				_ string,
				_ string,
			) (
				net.Conn,
				error,
			) {
				return (&net.Dialer{}).DialContext(ctx, "unix", d.socket)
			},
		},
	}
}

func (d ext) classify(
	err error,
) error {
	var opErr *net.OpError
	if errors.As(err, &opErr) && opErr.Op == dialOperation {
		return errNotRunning
	}
	var timeout net.Error
	if errors.As(err, &timeout) && timeout.Timeout() {
		return fmt.Errorf("%w: "+unreachableReason, errUnreachable, d.timeout)
	}
	return fmt.Errorf("cannot reach the crowbar daemon: %w", err)
}
