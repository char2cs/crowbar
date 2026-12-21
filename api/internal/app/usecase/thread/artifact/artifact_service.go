package artifact

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
	"github.com/char2cs/crowbar/api/internal/app/model/threadmapper"
)

type artifactService struct {
	evidence Evidence
	surface  TelemetrySurface
}

func (s *artifactService) Telemetry(
	ctx context.Context,
	id string,
) (
	telemetry model.ThreadTelemetryView,
	found bool,
) {
	if threadargument.RequireThread(id) != nil {
		return model.ThreadTelemetryView{}, false
	}
	if !s.surface.TelemetryOnSurface(ctx, id) {
		return model.ThreadTelemetryView{}, false
	}
	report, found := s.evidence.Telemetry(id)
	if !found {
		return model.ThreadTelemetryView{}, false
	}
	return threadmapper.TelemetryView(report), true
}

func (s *artifactService) Handoff(
	ctx context.Context,
	id string,
) (
	handoff string,
	err error,
) {
	if err = threadargument.RequireThread(id); err != nil {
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
	if err = threadargument.RequireThread(id); err != nil {
		return nil, fmt.Errorf("thread: blob: %w", err)
	}
	data, err = s.evidence.Blob(ctx, id, ref)
	if err != nil {
		return nil, fmt.Errorf("thread: blob %s of %s: %w", ref, id, err)
	}
	return data, nil
}

func New(
	evidence Evidence,
	surface TelemetrySurface,
) Artifact {
	return &artifactService{evidence: evidence, surface: surface}
}
