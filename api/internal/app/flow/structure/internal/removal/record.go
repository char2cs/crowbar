package removal

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/request"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

const (
	FolderDeleteKind domainoperation.Kind = "folder.delete"
	ThreadDeleteKind domainoperation.Kind = "thread.delete"
)

func folderSpec(
	req request.Delete,
) fact.Spec {
	return fact.Spec{
		ID:      req.Operation,
		Kind:    FolderDeleteKind,
		Label:   "Delete folder",
		Subject: fact.Subject{Space: req.Space, Folder: req.ID},
		Origin:  event.UserOrigin(),
	}
}

func threadSpec(
	req request.Delete,
) fact.Spec {
	return fact.Spec{
		ID:      req.Operation,
		Kind:    ThreadDeleteKind,
		Label:   "Delete thread",
		Subject: fact.Subject{Space: req.Space, Thread: thread.ID(req.ID)},
		Origin:  event.UserOrigin(),
	}
}

func (d *deletion) recorded(
	ctx context.Context,
	spec fact.Spec,
	remove func() error,
) error {
	if spec.ID == "" {
		return remove()
	}
	if _, err := d.starter.Start(ctx, spec); err != nil {
		return fmt.Errorf("structure: %s: start: %w", spec.Kind, err)
	}
	if err := remove(); err != nil {
		return d.refuse(ctx, spec, err)
	}
	if _, err := d.settler.Finish(ctx, spec.ID); !settled(err) {
		return fmt.Errorf("structure: %s: finish: %w", spec.Kind, err)
	}
	return nil
}

func (d *deletion) refuse(
	ctx context.Context,
	spec fact.Spec,
	cause error,
) error {
	if ctx.Err() != nil {
		return cause
	}
	if _, err := d.settler.Refuse(ctx, spec.ID, cause); !settled(err) {
		return errors.Join(cause, fmt.Errorf("structure: %s: record refusal: %w", spec.Kind, err))
	}
	return cause
}

func settled(
	err error,
) bool {
	return err == nil || errors.Is(err, problem.ErrConflict)
}
