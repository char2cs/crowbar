package space

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/rule"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func (s *space) Run(
	ctx context.Context,
	task owned.Task,
) error {
	if task.Operation.Kind != DeleteKind {
		return s.runOwned(ctx, task)
	}
	space := task.Operation.Space
	if err := s.removeOwned(ctx, task); err != nil {
		return fmt.Errorf("structure: delete space %s: %w", space, err)
	}
	if err := s.purgeThreads(ctx, space); err != nil {
		return fmt.Errorf("structure: delete space %s: %w", space, err)
	}
	if err := s.folders.Forget(ctx, space); err != nil {
		return fmt.Errorf("structure: delete space %s: folders: %w", space, err)
	}
	err := s.records.Delete(ctx, space)
	if err != nil && problem.CodeOf(err) != problem.NotFound {
		return fmt.Errorf("structure: delete space %s: record: %w", space, err)
	}
	return nil
}

func (s *space) runOwned(
	ctx context.Context,
	task owned.Task,
) error {
	op := task.Operation
	if op.Action == nil {
		return fmt.Errorf("structure: run %s: operation %s has no action", op.Kind, op.ID)
	}
	held, err := s.folders.Tree(ctx, op.Space)
	if err != nil {
		return fmt.Errorf("structure: run %s: tree: %w", op.Kind, err)
	}
	target, found := held.Tree.Folder(op.Folder)
	if !found {
		return nil
	}
	err = s.extensions.Act(ctx, owned.Action{
		Owner:     rule.OwnerOf(target),
		Folder:    target,
		Action:    op.Action.ID,
		Values:    string(op.Action.Values),
		Origin:    op.Origin,
		Key:       task.Key,
		Consent:   task.Consent,
		Operation: op.ID,
		State:     task.State,
	})
	if err != nil {
		return fmt.Errorf("structure: run %s: %w", op.Kind, err)
	}
	return nil
}
