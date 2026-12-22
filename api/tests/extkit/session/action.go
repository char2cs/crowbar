package session

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

const (
	ExtPath    = "/v1/ext/"
	ActionVerb = "/action"
	statusVerb = "/status"
	OriginPage = "page"
	OriginUser = "user"
)

type Action struct {
	ID       string          `json:"id"`
	Values   json.RawMessage `json:"values,omitempty"`
	Origin   string          `json:"origin"`
	SpaceID  string          `json:"spaceId,omitempty"`
	FolderID string          `json:"folderId,omitempty"`
	ThreadID string          `json:"threadId,omitempty"`
	Footer   bool            `json:"footer,omitempty"`
}

func (s *Session) Act(
	ctx context.Context,
	extension string,
	action Action,
) (
	value string,
	err error,
) {
	var result struct {
		Value string `json:"value"`
	}
	action.Footer = false
	if err = s.client.Call(ctx, http.MethodPost, ExtPath+extension+ActionVerb, action, &result); err != nil {
		return "", fmt.Errorf("act %s %s: %w", extension, action.ID, err)
	}
	return result.Value, nil
}

func (s *Session) Status(
	ctx context.Context,
	extension string,
) (
	status json.RawMessage,
	err error,
) {
	if err = s.client.Call(ctx, http.MethodGet, ExtPath+extension+statusVerb, nil, &status); err != nil {
		return nil, fmt.Errorf("status %s: %w", extension, err)
	}
	return status, nil
}
