package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"

	"github.com/char2cs/crowbar/api/tests/extkit/session/engine"
)

const (
	UnixNetwork     = "unix"
	unixBase        = "http://crowbar.local"
	contentTypeKey  = "Content-Type"
	contentTypeJSON = "application/json"
	healthPath      = "/v1/health"
)

var ErrNotUnixAddress = errors.New("extkit: address is not a unix socket")

type Client struct {
	socket string
	http   *http.Client
}

func New(
	address string,
) (
	caller Client,
	err error,
) {
	socket, isUnix := strings.CutPrefix(address, engine.HostUnix)
	if !isUnix || socket == "" {
		return Client{}, fmt.Errorf("new client: %q: %w", address, ErrNotUnixAddress)
	}
	caller = Client{socket: socket}
	caller.http = &http.Client{Transport: &http.Transport{DialContext: caller.Dial}}
	return caller, nil
}

func (c Client) Socket() string {
	return c.socket
}

func (c Client) Close() {
	c.http.CloseIdleConnections()
}

func (c Client) Health(
	ctx context.Context,
) error {
	return c.Call(ctx, http.MethodGet, healthPath, nil, nil)
}

func (c Client) Call(
	ctx context.Context,
	method string,
	path string,
	body any,
	out any,
) (
	err error,
) {
	payload, err := encodeBody(body)
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, method, unixBase+path, payload)
	if err != nil {
		return fmt.Errorf("call %s %s: %w", method, path, err)
	}
	request.Header.Set(contentTypeKey, contentTypeJSON)
	response, err := c.http.Do(request)
	if err != nil {
		return fmt.Errorf("call %s %s: %w", method, path, err)
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		return fmt.Errorf("call %s %s: read body: %w", method, path, err)
	}
	return decode(response.StatusCode, raw, out)
}

func (c Client) Dial(
	ctx context.Context,
	_ string,
	_ string,
) (
	net.Conn,
	error,
) {
	return (&net.Dialer{}).DialContext(ctx, UnixNetwork, c.socket)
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
		return nil, fmt.Errorf("encode request: %w", err)
	}
	return bytes.NewReader(encoded), nil
}

func decode(
	status int,
	raw []byte,
	out any,
) error {
	var env harnessEnvelope
	parsed := json.Unmarshal(raw, &env) == nil
	httpFailed := status >= http.StatusBadRequest
	envelopeFailed := parsed && !env.Success
	if httpFailed || envelopeFailed {
		return &CallError{Status: status, Code: env.Code, Message: env.Error}
	}
	nothingToDecode := out == nil || !parsed || len(env.Data) == 0
	if nothingToDecode {
		return nil
	}
	if err := json.Unmarshal(env.Data, out); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}

const idempotencyHeader = "Idempotency-Key"

func (c Client) CallKeyed(
	ctx context.Context,
	path string,
	key string,
	payload []byte,
	out any,
) (
	err error,
) {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, unixBase+path, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	request.Header.Set(contentTypeKey, contentTypeJSON)
	request.Header.Set(idempotencyHeader, key)
	response, err := c.http.Do(request)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		return fmt.Errorf("read body: %w", err)
	}
	return decode(response.StatusCode, raw, out)
}

func refusalOf(
	err error,
) (
	refusal *CallError,
) {
	if !errors.As(err, &refusal) || refusal.Status >= http.StatusInternalServerError {
		return nil
	}
	return refusal
}

func SameOutcome(
	first error,
	second error,
) (
	same bool,
) {
	if first == nil || second == nil {
		return first == nil && second == nil
	}
	a, b := refusalOf(first), refusalOf(second)
	return a != nil && b != nil && a.Status == b.Status && a.Code == b.Code
}
