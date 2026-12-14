package extkit

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/google/uuid"
)

const idempotencyHeader = "Idempotency-Key"

func newKey() string {
	return uuid.NewString()
}

func (s *HarnessSession) actKeyed(
	ctx context.Context,
	extension string,
	action HarnessAction,
	key string,
) (
	value string,
	err error,
) {
	payload, err := json.Marshal(action)
	if err != nil {
		return "", fmt.Errorf("act %s %s: %w", extension, action.ID, err)
	}
	var result struct {
		Value string `json:"value"`
	}
	path := extPath + extension + actionVerb
	if err = s.client.callKeyed(ctx, path, key, payload, &result); err != nil {
		return "", fmt.Errorf("act %s %s: %w", extension, action.ID, err)
	}
	return result.Value, nil
}

func (c HarnessClient) callKeyed(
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
