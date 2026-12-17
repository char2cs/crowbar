package extkit

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"

	"github.com/google/uuid"
)

const (
	idempotencyHeader = "Idempotency-Key"
	retryPathFormat   = "/v1/spaces/%s/threads/%s/retry"
)

func newKey() string {
	return uuid.NewString()
}

func (s *HarnessSession) fireKeyed(
	ctx context.Context,
	subject RerunSubject,
	action HarnessAction,
	key string,
) (
	value string,
	err error,
) {
	if !slices.Contains(subject.Retries, action.ID) {
		return s.actKeyed(ctx, subject.ID, action, key)
	}
	path := fmt.Sprintf(retryPathFormat, action.SpaceID, action.ThreadID)
	if err = s.client.callKeyed(ctx, path, key, nil, nil); err != nil {
		return "", fmt.Errorf("retry %s of %s: %w", action.ID, action.ThreadID, err)
	}
	return "", nil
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
