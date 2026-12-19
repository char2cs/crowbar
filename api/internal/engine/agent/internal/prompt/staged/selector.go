package staged

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"

	modelselection "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type Selector struct {
	deps Deps
}

func New(
	deps Deps,
) *Selector {
	return &Selector{deps: deps}
}

func (s *Selector) Set(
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

func (s *Selector) Commit(
	ctx context.Context,
	threadID string,
	selection *modelselection.Chat,
) error {
	if selection == nil || s.holds(ctx, threadID, *selection) {
		return nil
	}
	if err := s.deps.Guard.RequireAccepting(ctx, threadID); err != nil {
		return err
	}
	return s.setHeld(ctx, threadID, selection.Model, selection.Effort)
}

func (s *Selector) holds(
	ctx context.Context,
	threadID string,
	selection modelselection.Chat,
) bool {
	current, err := s.deps.Records.Get(ctx, threadID)
	return err == nil && current.Model == selection.Model && current.Effort == selection.Effort
}

func (s *Selector) setHeld(
	ctx context.Context,
	threadID string,
	modelID string,
	effort string,
) error {
	before, beforeErr := s.deps.Records.Get(ctx, threadID)
	if err := s.deps.Selections.SetSelection(ctx, threadID, modelID, effort); err != nil {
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
		s.divide(ctx, threadID, transcript.LedgerMarkerModelChanged, modelID)
	}
	if effort != before.Effort && effort != cmp.Or(before.Effort, st.ReportedEffort()) {
		s.divide(ctx, threadID, transcript.LedgerMarkerEffortChanged, effort)
	}
	return nil
}
