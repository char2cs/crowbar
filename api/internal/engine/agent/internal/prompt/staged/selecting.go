package staged

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"

	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"
)

type selecting struct {
	deps Deps
}

func New(
	deps Deps,
) Selector {
	return &selecting{deps: deps}
}

func (s *selecting) Set(
	ctx context.Context,
	threadID string,
	modelID string,
	effort string,
) error {
	hold, _, err := s.deps.Holds.Acquire(ctx, threadID)
	if err != nil {
		return fmt.Errorf("prompt: set selection: %w", err)
	}
	defer hold.Release()
	if err := s.Validate(ctx, threadID, "", &modelselection.Chat{Model: modelID, Effort: effort}); err != nil {
		return err
	}
	return s.setHeld(ctx, threadID, modelID, effort)
}

func (s *selecting) Commit(
	ctx context.Context,
	threadID string,
	selection *modelselection.Chat,
) error {
	if selection == nil || s.holds(ctx, threadID, *selection) {
		return nil
	}
	if err := s.deps.RequireAccepting(ctx, threadID); err != nil {
		return err
	}
	return s.setHeld(ctx, threadID, selection.Model, selection.Effort)
}

func (s *selecting) holds(
	ctx context.Context,
	threadID string,
	selection modelselection.Chat,
) bool {
	current, err := s.deps.Record(ctx, threadID)
	return err == nil && current.Model == selection.Model && current.Effort == selection.Effort
}

func (s *selecting) setHeld(
	ctx context.Context,
	threadID string,
	modelID string,
	effort string,
) error {
	before, beforeErr := s.deps.Record(ctx, threadID)
	if err := s.deps.SetSelection(ctx, threadID, modelID, effort); err != nil {
		return err
	}
	st, err := s.deps.Ledger.State(ctx, threadID)
	if err != nil || beforeErr != nil {
		slog.WarnContext(ctx, "prompt: skip selection dividers", "thread_id", threadID, "err", errors.Join(beforeErr, err))
		return nil
	}
	if _, turned := st.LastTurn(); !turned {
		return nil
	}
	if modelID != before.Model {
		s.divide(ctx, threadID, session.MarkerModelChanged, modelID)
	}
	if effort != before.Effort && effort != cmp.Or(before.Effort, st.ReportedEffort()) {
		s.divide(ctx, threadID, session.MarkerEffortChanged, effort)
	}
	return nil
}
