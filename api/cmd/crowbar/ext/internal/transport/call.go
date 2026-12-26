package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/char2cs/crowbar/api/cmd/crowbar/client"
)

func Call[T any](
	ctx context.Context,
	deps Transport,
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
	var env client.Envelope[T]
	if err = json.Unmarshal(raw, &env); err != nil {
		return zero, fmt.Errorf("daemon returned an unreadable response: %w", err)
	}
	if !env.Success {
		return zero, errors.New(env.Error)
	}
	return env.Data, nil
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
