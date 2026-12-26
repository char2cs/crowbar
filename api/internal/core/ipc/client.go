package ipc

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

type Client struct {
	http *http.Client
}

func (c *Client) Get(
	ctx context.Context,
	path string,
) (
	_ int,
	_ []byte,
	err error,
) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://unix"+path, nil)
	if err != nil {
		return 0, nil, fmt.Errorf("ipc: request: %w", err)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("ipc: do: %w", err)
	}
	defer func() {
		err = errors.Join(err, resp.Body.Close())
	}()
	return readResponse(resp)
}

func (c *Client) PostJSON(
	ctx context.Context,
	path string,
	body any,
) (
	int,
	[]byte,
	error,
) {
	return c.doJSON(ctx, http.MethodPost, path, body)
}

func (c *Client) doJSON(
	ctx context.Context,
	method string,
	path string,
	body any,
) (
	_ int,
	_ []byte,
	err error,
) {
	buf, err := json.Marshal(body)
	if err != nil {
		return 0, nil, fmt.Errorf("ipc: marshal: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, method, "http://unix"+path, bytes.NewReader(buf))
	if err != nil {
		return 0, nil, fmt.Errorf("ipc: request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("ipc: do: %w", err)
	}
	defer func() {
		err = errors.Join(err, resp.Body.Close())
	}()
	return readResponse(resp)
}

func readResponse(
	resp *http.Response,
) (
	int,
	[]byte,
	error,
) {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, nil, fmt.Errorf("ipc: read body: %w", err)
	}
	return resp.StatusCode, body, nil
}
