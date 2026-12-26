package session

import (
	"context"
	"fmt"
	"net/http"
)

const (
	extensionPath = "/v1/extensions/"
	enableVerb    = "/enable"
	disableVerb   = "/disable"
	restartVerb   = "/restart"
)

func (s *Session) Enable(
	ctx context.Context,
	id string,
) error {
	return s.power(ctx, id, enableVerb)
}

func (s *Session) Disable(
	ctx context.Context,
	id string,
) error {
	return s.power(ctx, id, disableVerb)
}

func (s *Session) RestartExtension(
	ctx context.Context,
	id string,
) error {
	return s.power(ctx, id, restartVerb)
}

func (s *Session) power(
	ctx context.Context,
	id string,
	verb string,
) error {
	if err := s.client.Call(ctx, http.MethodPost, extensionPath+id+verb, nil, nil); err != nil {
		return fmt.Errorf("%s %s: %w", verb, id, err)
	}
	return nil
}
