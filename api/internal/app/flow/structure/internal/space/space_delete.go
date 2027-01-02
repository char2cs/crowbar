package space

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder/owned"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
)

const DeleteKind domainoperation.Kind = "space.delete"

const spaceDeleteLabel = "Delete space"

func (s *space) Delete(
	ctx context.Context,
	space string,
) error {
	op, err := s.starter.Start(ctx, fact.Spec{
		Kind:    DeleteKind,
		Label:   spaceDeleteLabel,
		Subject: fact.Subject{Space: space},
		Origin:  event.UserOrigin(),
	})
	if err != nil {
		return fmt.Errorf("structure: delete space %s: start: %w", space, err)
	}
	intent := fact.Intent{
		Origin:        op.Origin,
		Action:        &call.Action{ID: DeleteKind.String(), Target: space},
		Consent:       consent.KeepWorkAtRisk,
		ResumeConsent: consent.KeepWorkAtRisk,
	}
	if err = s.intents.Store(ctx, op.ID, intent); err != nil {
		return s.abandon(ctx, op.ID, fmt.Errorf("structure: delete space %s: store: %w", space, err))
	}
	task := owned.Task{Operation: op, Key: op.AttemptKey(), Consent: intent.Consent}
	if err = s.Run(ctx, task); err != nil {
		return s.abandon(ctx, op.ID, err)
	}
	if _, err = s.settler.Finish(ctx, op.ID); err != nil {
		return fmt.Errorf("structure: delete space %s: finish: %w", space, err)
	}
	return nil
}

func (s *space) abandon(
	ctx context.Context,
	id string,
	cause error,
) error {
	if ctx.Err() != nil {
		return cause
	}
	if _, err := s.settler.Refuse(ctx, id, cause); err != nil {
		return errors.Join(cause, fmt.Errorf("structure: delete space: record refusal: %w", err))
	}
	return cause
}
