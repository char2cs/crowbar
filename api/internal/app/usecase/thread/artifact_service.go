package thread

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type artifactService struct {
	evidence Evidence
}

func (s *artifactService) Telemetry(
	id string,
) (
	telemetry agent.Telemetry,
	found bool,
) {
	if requireThread(id) != nil {
		return agent.Telemetry{}, false
	}
	return s.evidence.Telemetry(id)
}

func (s *artifactService) Handoff(
	ctx context.Context,
	id string,
) (
	handoff string,
	err error,
) {
	if err = requireThread(id); err != nil {
		return "", fmt.Errorf("thread: handoff: %w", err)
	}
	handoff, err = s.evidence.Handoff(ctx, id)
	if err != nil {
		return "", fmt.Errorf("thread: handoff %s: %w", id, err)
	}
	return handoff, nil
}

func (s *artifactService) Blob(
	ctx context.Context,
	id string,
	ref string,
) (
	data []byte,
	err error,
) {
	if err = requireThread(id); err != nil {
		return nil, fmt.Errorf("thread: blob: %w", err)
	}
	data, err = s.evidence.Blob(ctx, id, ref)
	if err != nil {
		return nil, fmt.Errorf("thread: blob %s of %s: %w", ref, id, err)
	}
	return data, nil
}
