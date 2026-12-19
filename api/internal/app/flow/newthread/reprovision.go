package newthread

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Reprovision struct {
	reader ReprovisionReader
	roster ReprovisionRoster
	retry  ReprovisionRetry
}

func NewReprovision(
	reader ReprovisionReader,
	roster ReprovisionRoster,
	retry ReprovisionRetry,
) *Reprovision {
	return &Reprovision{reader: reader, roster: roster, retry: retry}
}

func (r *Reprovision) Retry(
	ctx context.Context,
	thread thread.ID,
) error {
	id := thread.String()
	op, err := r.reader.Get(ctx, id)
	if err != nil {
		return fmt.Errorf("newthread: reprovision %s: %w", id, err)
	}
	if op == nil {
		return fmt.Errorf("newthread: reprovision %s: %w", id, problem.ErrNotFound)
	}
	req, err := requestOf(*op)
	if err != nil {
		return err
	}
	who, err := r.roster.Of(ctx, req.Space, req.Folder)
	if err != nil {
		return fmt.Errorf("newthread: reprovision %s: %w", id, err)
	}
	if _, err = r.retry.Run(ctx, RetryInput{Thread: id, Owner: who.Owner, Declared: who.Declared}); err != nil {
		return fmt.Errorf("newthread: reprovision %s: %w", id, err)
	}
	return nil
}
