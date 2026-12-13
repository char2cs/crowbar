package extkit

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
)

const (
	unixNetwork     = "unix"
	unixBase        = "http://crowbar.local"
	contentTypeKey  = "Content-Type"
	contentTypeJSON = "application/json"
	healthPath      = "/v1/health"
)

var ErrNotUnixAddress = errors.New("extkit: address is not a unix socket")

type HarnessClient struct {
	socket string
	http   *http.Client
}

func NewHarnessClient(
	address string,
) (
	client HarnessClient,
	err error,
) {
	socket, isUnix := strings.CutPrefix(address, hostUnix)
	if !isUnix || socket == "" {
		return HarnessClient{}, fmt.Errorf("new client: %q: %w", address, ErrNotUnixAddress)
	}
	client = HarnessClient{socket: socket}
	client.http = &http.Client{Transport: &http.Transport{DialContext: client.dial}}
	return client, nil
}

func (c HarnessClient) Socket() string {
	return c.socket
}

func (c HarnessClient) Close() {
	c.http.CloseIdleConnections()
}

func (c HarnessClient) Health(
	ctx context.Context,
) error {
	return c.Call(ctx, http.MethodGet, healthPath, nil, nil)
}

func (c HarnessClient) Call(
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

func (c HarnessClient) dial(
	ctx context.Context,
	_ string,
	_ string,
) (
	net.Conn,
	error,
) {
	return (&net.Dialer{}).DialContext(ctx, unixNetwork, c.socket)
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
		return &HarnessCallError{Status: status, Code: env.Code, Message: env.Error}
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
