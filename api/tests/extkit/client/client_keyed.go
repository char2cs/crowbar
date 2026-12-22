package client

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
)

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
