package reprovisioning

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/input"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread/internal/request"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type reprovision struct {
	reader  Reader
	roster  Roster
	retry   Retry
	folders Folders
}

func New(
	reader Reader,
	roster Roster,
	retry Retry,
	folders Folders,
) Reprovisioner {
	return &reprovision{reader: reader, roster: roster, retry: retry, folders: folders}
}

func (r *reprovision) Retry(
	ctx context.Context,
	subject thread.ID,
) error {
	id := subject.String()
	op, err := r.reader.Get(ctx, id)
	if err != nil {
		return fmt.Errorf("newthread: reprovision %s: %w", id, err)
	}
	if op == nil {
		return fmt.Errorf("newthread: reprovision %s: %w", id, problem.ErrNotFound)
	}
	req, err := request.Of(*op)
	if err != nil {
		return err
	}
	who, err := r.roster.Of(ctx, req.Space, req.Folder)
	if err != nil {
		return fmt.Errorf("newthread: reprovision %s: %w", id, err)
	}
	if _, err = r.retry.Run(ctx, input.Retry{Thread: id, Owner: who.Owner, Declared: who.Declared}); err != nil {
		return fmt.Errorf("newthread: reprovision %s: %w", id, err)
	}
	return nil
}
