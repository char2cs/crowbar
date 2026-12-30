package extension

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/interopport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/supplier"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/host"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	wasmcrash "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"

	"github.com/char2cs/crowbar/api/internal/domain/problem"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/courier"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

const (
	carryWarning = "extension: event not delivered"
	lostThread   = "extension: thread %s: %w"
	lostSpace    = "extension: space %s: %w"
	lostFolder   = "extension: folder %s: %w"
	badReceipt   = "extension: receipt %s: %w"

	announceStarted = "extension: crowbar.started not prepared"
	undelivered     = "extension: undelivered events cannot be read"
)

type carrier struct {
	engine *engine
}

func (c carrier) Carry(
	ctx context.Context,
	errand courier.Errand,
) {
	if !c.engine.On(errand.Extension) {
		return
	}
	call, err := c.deliver(ctx, errand)
	stopping := ctx.Err() != nil
	if err != nil && !stopping {
		c.engine.logger.WarnContext(ctx, carryWarning, "extension", errand.Extension, "event", errand.Event, "space", call.SpaceID, "folder", errand.FolderKey, "error", err)
	}
}

func (c carrier) deliver(
	ctx context.Context,
	errand courier.Errand,
) (
	call scope.ContextCall,
	err error,
) {
	call, err = c.destination(ctx, errand)
	if problem.CodeOf(err) == problem.NotFound {
		return call, c.drop(ctx, errand)
	}
	if err != nil {
		return call, err
	}
	return call, c.hand(ctx, errand, call)
}

func (c carrier) drop(
	ctx context.Context,
	errand courier.Errand,
) error {
	if errand.From == nil {
		return nil
	}
	return errand.From.Delivered(ctx, errand)
}

func (c carrier) hand(
	ctx context.Context,
	errand courier.Errand,
	call scope.ContextCall,
) error {
	if errand.Receipt != "" {
		return c.answered(ctx, errand, call)
	}
	target := cmp.Or(call.FolderID, call.ThreadID.String(), call.SpaceID)
	return c.engine.Signal(ctx, errand.Extension, errand.Event, target, signalPayload, call)
}

func (c carrier) answered(
	ctx context.Context,
	errand courier.Errand,
	call scope.ContextCall,
) error {
	held, err := errand.From.Undelivered(ctx, errand.Extension)
	if err != nil || !slices.Contains(held, errand) {
		return err
	}
	call.IdempotencyKey, err = idempotency.NewKey(errand.Receipt)
	if err != nil {
		return fmt.Errorf(badReceipt, errand.Receipt, err)
	}
	if err = c.handled(ctx, errand, call); err != nil {
		return err
	}
	if err = errand.From.Delivered(ctx, errand); err != nil {
		return err
	}
	c.engine.redeliver(ctx, errand.Extension)
	return nil
}

func (c carrier) handled(
	ctx context.Context,
	errand courier.Errand,
	call scope.ContextCall,
) (
	err error,
) {
	for range ceiling.FailuresInARow {
		err = c.attempt(ctx, errand, call)
		var trap *wasmcrash.Error
		if !errors.As(err, &trap) {
			return err
		}
	}
	return err
}

func (c carrier) attempt(
	ctx context.Context,
	errand courier.Errand,
	call scope.ContextCall,
) error {
	job := jobName(errand.Event, call.Place(), errand.Receipt)
	if c.engine.containment.Status.Stopped(errand.Extension, job) {
		return nil
	}
	err := c.call(ctx, errand, call)
	if err == nil {
		c.engine.containment.Tries.Forget(errand.Extension, job)
	}
	if !counts(ctx, err) {
		return err
	}
	if c.engine.containment.Tries.Tried(errand.Extension, job, reasonOf(err)) {
		return nil
	}
	return err
}

func (c carrier) call(
	ctx context.Context,
	errand courier.Errand,
	call scope.ContextCall,
) error {
	route := host.CallRoute(pool.Demand{Lane: pool.Background, Kind: errand.Event})
	exports, err := c.engine.instances.Exports(ctx, errand.Extension, route, c.engine.guard.Standard)
	if err != nil {
		return err
	}
	built, err := c.engine.contract.Event(call, errand.Event)
	if err != nil {
		return err
	}
	return exports.OnEvent(ctx, errand.Receipt, errand.Event, errand.Payload, built)
}

func counts(
	ctx context.Context,
	err error,
) bool {
	var off verdict.Off
	if ctx.Err() != nil || errors.As(err, &off) {
		return false
	}
	var said model.GuestReason
	var trap *wasmcrash.Error
	return errors.As(err, &said) || errors.As(err, &trap)
}

func reasonOf(
	err error,
) string {
	var trap *wasmcrash.Error
	if errors.As(err, &trap) {
		return trap.Kind()
	}
	return err.Error()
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

func (e *engine) started(
	caller context.Context,
	id domainextension.ID,
) {
	ctx := context.WithoutCancel(caller)
	if err := e.raised.Starts.Announce(ctx, id); err != nil {
		e.logger.WarnContext(ctx, announceStarted, "extension", id, "error", err)
	}
	e.redeliver(ctx, id)
}

func (e *engine) redeliver(
	ctx context.Context,
	id domainextension.ID,
) {
	for _, keeper := range e.raised.Keepers {
		errands, err := keeper.Undelivered(ctx, id)
		if err != nil {
			e.logger.WarnContext(ctx, undelivered, "extension", id, "error", err)
		}
		e.errands.Sender.Send(errands...)
	}
}

func (e *engine) afterTrap(
	ctx context.Context,
	id domainextension.ID,
) {
	built, found := bound.Bound(ctx)
	starting := found && built.Origin.Name() == event.CrowbarStarted.String()
	if starting {
		return
	}
	e.started(ctx, id)
}

func (e *engine) ended(
	ctx context.Context,
	id domainextension.ID,
	err error,
) {
	if err == nil {
		e.redeliver(context.WithoutCancel(ctx), id)
	}
}

func (e *engine) signalling(
	next supplier.Router,
) supplier.Router {
	return func(
		ctx context.Context,
		provider domainextension.ID,
		lane interopport.InteropLane,
		iface string,
		function string,
		args string,
		built model.Context,
		chain bound.ContextChain,
	) (
		result string,
		err error,
	) {
		result, err = next(ctx, provider, lane, iface, function, args, built, chain)
		e.ended(ctx, provider, err)
		return result, err
	}
}
