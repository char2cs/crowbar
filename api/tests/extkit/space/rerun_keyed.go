package space

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
)

const (
	retryPathFormat = "/v1/spaces/%s/threads/%s/retry"
)

func NewKey() string {
	return uuid.NewString()
}

func FireKeyed(
	ctx context.Context,
	s *session.Session,
	subj manifest.Subject,
	action session.Action,
	key string,
) (
	value string,
	err error,
) {
	if !slices.Contains(subj.Retries, action.ID) {
		return actKeyed(ctx, s, subj.ID, action, key)
	}
	path := fmt.Sprintf(retryPathFormat, action.SpaceID, action.ThreadID)
	if err = s.Client().CallKeyed(ctx, path, key, nil, nil); err != nil {
		return "", fmt.Errorf("retry %s of %s: %w", action.ID, action.ThreadID, err)
	}
	return "", nil
}

func actKeyed(
	ctx context.Context,
	s *session.Session,
	extension string,
	action session.Action,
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
	path := session.ExtPath + extension + session.ActionVerb
	if err = s.Client().CallKeyed(ctx, path, key, payload, &result); err != nil {
		return "", fmt.Errorf("act %s %s: %w", extension, action.ID, err)
	}
	return result.Value, nil
}
