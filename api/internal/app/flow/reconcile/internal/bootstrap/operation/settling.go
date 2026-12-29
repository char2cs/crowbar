package operation

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/bootstrap/operation/settlement"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile/internal/stored/lookup"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

type settling struct {
	attempts lookup.StoredAttempts
	settler  settlement.BootOpSettler
}

func (s settling) reopen(
	ctx context.Context,
	id string,
) error {
	if _, err := s.attempts.BeginAttempt(ctx, id); err != nil {
		return fmt.Errorf("reconcile: operations %s: begin attempt: %w", id, err)
	}
	return nil
}

func (s settling) cancel(
	ctx context.Context,
	id string,
) error {
	if err := s.reopen(ctx, id); err != nil {
		return err
	}
	if _, err := s.settler.Cancel(ctx, id); err != nil {
		return fmt.Errorf("reconcile: operations %s: cancel: %w", id, err)
	}
	return nil
}

func (s settling) finish(
	ctx context.Context,
	id string,
) error {
	if err := s.reopen(ctx, id); err != nil {
		return err
	}
	if _, err := s.settler.Finish(ctx, id); err != nil {
		return fmt.Errorf("reconcile: operations %s: finish: %w", id, err)
	}
	return nil
}

func (s settling) fail(
	ctx context.Context,
	id string,
	cause error,
) error {
	if err := s.reopen(ctx, id); err != nil {
		return err
	}
	if _, err := s.settler.Fail(ctx, id, cause); err != nil {
		return fmt.Errorf("reconcile: operations %s: fail: %w", id, err)
	}
	return nil
}

func (s settling) reject(
	ctx context.Context,
	op domainoperation.Operation,
	cause error,
) error {
	if _, err := s.settler.Reject(ctx, op.ID, cause); err != nil {
		return fmt.Errorf("reconcile: operations %s: reject: %w", op.ID, err)
	}
	slog.WarnContext(ctx, "reconcile: closed an operation that can no longer be carried out",
		"operation", op.ID, "kind", op.Kind.String(), "space", op.Space, "err", cause)
	return nil
}
