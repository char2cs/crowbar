package lsp

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/subscription/join"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/file"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type deltas struct {
	locator     file.Locator
	diagnostics Diagnostics
}

func NewDeltas(
	locator file.Locator,
	diagnostics Diagnostics,
) join.Deltas {
	return &deltas{locator: locator, diagnostics: diagnostics}
}

func (d *deltas) Deltas(
	ctx context.Context,
	scope subscription.Scope,
	fact event.Fact,
) (
	held []topic.Delta,
	err error,
) {
	if fact.Name != event.Diagnostics {
		return nil, nil
	}
	at, err := d.locator.Locate(ctx, scope.Key)
	if problem.CodeOf(err) == problem.NotFound {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("stream: lsp %s: %w", scope.Key, err)
	}
	if at.Root != fact.Target {
		return nil, nil
	}
	frame, err := diagnosticsFrame(scope.Key, d.diagnostics.DiagnosticsSnapshot(at.Root))
	if err != nil {
		return nil, err
	}
	return []topic.Delta{{Frame: frame}}, nil
}
