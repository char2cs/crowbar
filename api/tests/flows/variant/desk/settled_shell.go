package desk

import (
	"context"
	"fmt"
)

type settledRestarter struct {
	restarter   Restarter
	supervision Supervision
}

func Settled(
	ctx context.Context,
	shell Shell,
) (
	settled Shell,
	err error,
) {
	if shell.Supervision == nil {
		return shell, nil
	}
	if err = shell.Supervision.Settled(ctx); err != nil {
		return Shell{}, fmt.Errorf("settle shell: %w", err)
	}
	if shell.Restarter != nil {
		shell.Restarter = settledRestarter{restarter: shell.Restarter, supervision: shell.Supervision}
	}
	return shell, nil
}

func (r settledRestarter) Restart(
	ctx context.Context,
) error {
	if err := r.restarter.Restart(ctx); err != nil {
		return err
	}
	if err := r.supervision.Settled(ctx); err != nil {
		return fmt.Errorf("settle restarted shell: %w", err)
	}
	return nil
}
