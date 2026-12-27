package extension

import (
	"cmp"
	"context"
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/problem"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/courier"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/crash"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

const (
	carryWarning = "extension: event not delivered"
	lostThread   = "extension: thread %s: %w"
	lostSpace    = "extension: space %s: %w"
	lostFolder   = "extension: folder %s: %w"
)

type carrier struct {
	engine *engine
}

func (c carrier) Pause(
	owner domainextension.ID,
) time.Duration {
	status := c.engine.containment.Status.Status(owner)
	if status.State != crash.StateBackoff {
		return 0
	}
	return status.RetryAt.Sub(c.engine.clock.Now())
}

func (c carrier) Carry(
	ctx context.Context,
	errand courier.Errand,
) {
	if !c.engine.On(errand.Extension) {
		return
	}
	call, err := c.destination(ctx, errand)
	if problem.CodeOf(err) == problem.NotFound {
		return
	}
	if err == nil {
		target := cmp.Or(call.FolderID, call.ThreadID.String(), call.SpaceID)
		err = c.engine.Signal(ctx, errand.Extension, errand.Event, target, signalPayload, call)
	}
	stopping := ctx.Err() != nil
	if err != nil && !stopping {
		c.engine.logger.WarnContext(ctx, carryWarning, "extension", errand.Extension, "event", errand.Event, "space", call.SpaceID, "folder", errand.FolderKey, "error", err)
	}
}

func (c carrier) destination(
	ctx context.Context,
	errand courier.Errand,
) (
	call scope.ContextCall,
	err error,
) {
	spaceID, err := c.spaceOf(ctx, errand)
	if err != nil {
		return call, err
	}
	call, err = c.engine.scope(ctx, spaceID)
	if err != nil {
		return call, fmt.Errorf(lostSpace, spaceID, err)
	}
	call.ThreadID = errand.ThreadID
	return c.placed(ctx, errand, call)
}

func (c carrier) spaceOf(
	ctx context.Context,
	errand courier.Errand,
) (
	spaceID string,
	err error,
) {
	if errand.ThreadID == "" {
		return errand.SpaceID, nil
	}
	info, err := c.engine.threads.Get(ctx, errand.ThreadID)
	if err != nil {
		return "", fmt.Errorf(lostThread, errand.ThreadID, err)
	}
	return info.SpaceID, nil
}

func (c carrier) placed(
	ctx context.Context,
	errand courier.Errand,
	call scope.ContextCall,
) (
	placed scope.ContextCall,
	err error,
) {
	if errand.FolderKey == "" {
		return call, nil
	}
	held, found, err := c.engine.folders.ByKey(ctx, errand.Extension, call.SpaceID, errand.FolderKey)
	if err == nil && !found {
		err = fault.NotFound{What: string(errand.FolderKey)}
	}
	if err != nil {
		return call, fmt.Errorf(lostFolder, errand.FolderKey, err)
	}
	call.FolderID = held.ID
	call.FolderKey = errand.FolderKey
	call.Cwd = held.Path
	return call, nil
}
