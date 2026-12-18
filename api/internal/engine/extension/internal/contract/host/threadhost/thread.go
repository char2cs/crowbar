package threadhost

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/gate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/threadhost/threadport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/wire"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const (
	threadsFailure = "contract: threads %s: %w"
	needsSpace     = "a Space is required"
	notOwnedFolder = "the folder is not one this extension owns"
	outOfScope     = "the thread is outside what this extension may reach"

	startRefusal  = "agents:start needs a call chain rooted in a user or agent action"
	deleteRefusal = "threads.delete needs a call chain rooted in a user action"
)

type Threads interface {
	Get(
		ctx context.Context,
		id string,
	) (
		result runtime.Result[runtime.ThreadInfo, runtime.Error],
		err error,
	)
	List(
		ctx context.Context,
		folder string,
	) (
		result runtime.Result[[]runtime.ThreadInfo, runtime.Error],
		err error,
	)
	Delete(
		ctx context.Context,
		id string,
	) (
		result runtime.Result[runtime.Unit, runtime.Error],
		err error,
	)
	Post(
		ctx context.Context,
		id string,
		body string,
	) (
		result runtime.Result[runtime.Unit, runtime.Error],
		err error,
	)
	Create(
		ctx context.Context,
		wired runtime.ThreadSpec,
	) (
		result runtime.Result[string, runtime.Error],
		err error,
	)
	Move(
		ctx context.Context,
		id string,
		folder string,
		prepare *string,
		prepareValues *string,
	) (
		result runtime.Result[runtime.Unit, runtime.Error],
		err error,
	)
}
type threads struct {
	owner domain.ExtensionID
	gate  gate.Gate
	ports threadport.Ports
}

func New(
	owner domain.ExtensionID,
	gate gate.Gate,
	ports threadport.Ports,
) Threads {
	return &threads{owner: owner, gate: gate, ports: ports}
}

func (t *threads) authorize(
	ctx context.Context,
	admits func(model.Context) bool,
	refusal string,
) (
	call model.Context,
	err error,
) {
	call, err = bound.Required(ctx)
	if err != nil {
		return model.Context{}, err
	}
	if !admits(call) {
		return call, verdict.Denied{Denial: verdict.Refused{Reason: refusal}}
	}
	_, err = t.gate.Require(ctx, registry.AgentsStartCapability)
	return call, err
}

func (t *threads) requireOwned(
	ctx context.Context,
	space string,
	key model.FolderKey,
) error {
	if space == "" {
		return fault.Invalid{Reason: needsSpace}
	}
	listed, err := t.ports.Lister.List(ctx, t.owner, space)
	if err != nil {
		return fmt.Errorf(threadsFailure, "list folders", err)
	}
	if wire.FindFolder(listed, key) == nil {
		return fault.Invalid{Reason: notOwnedFolder}
	}
	return nil
}

func (t *threads) sits(
	ctx context.Context,
	info threadview.ThreadInfo,
) (
	found bool,
	err error,
) {
	owned, err := t.ports.Lister.List(ctx, t.owner, info.SpaceID)
	if err != nil {
		return false, fmt.Errorf(threadsFailure, "list folders", err)
	}
	for _, one := range owned {
		found, err = t.holds(ctx, info, model.FolderKey(one.OwnerKey))
		if err != nil || found {
			return found, err
		}
	}
	return false, nil
}

func (t *threads) holds(
	ctx context.Context,
	info threadview.ThreadInfo,
	key model.FolderKey,
) (
	found bool,
	err error,
) {
	held, err := t.ports.Reader.List(ctx, t.owner, info.SpaceID, key)
	if err != nil {
		return false, fmt.Errorf(threadsFailure, "list threads", err)
	}
	return slices.ContainsFunc(held, func(thread threadview.ThreadInfo) bool { return thread.ID == info.ID }), nil
}

func startsFromUserOrAgent(
	call model.Context,
) bool {
	kind := call.Origin.Kind()
	return kind == domain.OriginKindUser || kind == domain.OriginKindAgent
}

func startsFromUser(
	call model.Context,
) bool {
	return call.Origin.IsUser()
}

func inMigrate(
	call model.Context,
) bool {
	return call.Origin.Kind() == domain.OriginKindEvent && call.Origin.Name() == scope.MigrateOrigin
}

func movesFrom(
	call model.Context,
) bool {
	return startsFromUserOrAgent(call) || inMigrate(call)
}

func (t *threads) Get(
	ctx context.Context,
	id string,
) (
	result runtime.Result[runtime.ThreadInfo, runtime.Error],
	err error,
) {
	return wire.ImportResult(t.get(ctx, domain.ThreadID(id))), nil
}

func (t *threads) get(
	ctx context.Context,
	id domain.ThreadID,
) (
	wired runtime.ThreadInfo,
	err error,
) {
	call, err := bound.Required(ctx)
	if err != nil {
		return runtime.ThreadInfo{}, err
	}
	info, err := t.ports.Reader.Get(ctx, id)
	if err != nil {
		return runtime.ThreadInfo{}, fmt.Errorf(threadsFailure, "get", err)
	}
	readable, err := t.readable(ctx, call, info)
	if err != nil {
		return runtime.ThreadInfo{}, err
	}
	if !readable {
		return runtime.ThreadInfo{}, fault.NotFound{What: "thread " + id.String()}
	}
	return wire.Thread(info), nil
}

func (t *threads) readable(
	ctx context.Context,
	call model.Context,
	info threadview.ThreadInfo,
) (
	readable bool,
	err error,
) {
	own := call.ThreadID != "" && call.ThreadID == info.ID && call.Origin.Kind() != domain.OriginKindPage
	if own || t.ports.Creations.CreatedThread(ctx, info.ID) {
		return true, nil
	}
	return t.sits(ctx, info)
}

func (t *threads) List(
	ctx context.Context,
	folder string,
) (
	result runtime.Result[[]runtime.ThreadInfo, runtime.Error],
	err error,
) {
	return wire.ImportResult(t.list(ctx, model.FolderKey(folder))), nil
}

func (t *threads) list(
	ctx context.Context,
	key model.FolderKey,
) (
	listed []runtime.ThreadInfo,
	err error,
) {
	call, err := bound.Required(ctx)
	if err != nil {
		return nil, err
	}
	if err = t.requireOwned(ctx, call.SpaceID, key); err != nil {
		return nil, err
	}
	held, err := t.ports.Reader.List(ctx, t.owner, call.SpaceID, key)
	if err != nil {
		return nil, fmt.Errorf(threadsFailure, "list", err)
	}
	return wire.Threads(held), nil
}

func (t *threads) Delete(
	ctx context.Context,
	id string,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	return wire.ImportResult(runtime.Unit{}, t.delete(ctx, domain.ThreadID(id))), nil
}

func (t *threads) delete(
	ctx context.Context,
	id domain.ThreadID,
) error {
	if _, err := t.authorize(ctx, startsFromUser, deleteRefusal); err != nil {
		return err
	}
	info, err := t.ports.Reader.Get(ctx, id)
	if err != nil {
		return fmt.Errorf(threadsFailure, "get", err)
	}
	listed, err := t.sits(ctx, info)
	if err != nil {
		return err
	}
	if !listed {
		return verdict.Denied{Denial: verdict.Refused{Reason: outOfScope}}
	}
	if err = t.ports.Deleter.Delete(ctx, id); err != nil {
		return deleteFailure(err)
	}
	return nil
}

func deleteFailure(
	err error,
) error {
	if problem.CodeOf(err) == problem.OperationRunning {
		return verdict.Denied{Denial: verdict.Refused{Reason: err.Error()}}
	}
	return fmt.Errorf(threadsFailure, "delete", err)
}

const notCreated = "only threads this extension created"

func (t *threads) Post(
	ctx context.Context,
	id string,
	body string,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	return wire.ImportResult(runtime.Unit{}, t.post(ctx, domain.ThreadID(id), body)), nil
}

func (t *threads) post(
	ctx context.Context,
	id domain.ThreadID,
	body string,
) error {
	if _, err := t.authorize(ctx, startsFromUserOrAgent, startRefusal); err != nil {
		return err
	}
	if !t.ports.Creations.CreatedThread(ctx, id) {
		return verdict.Denied{Denial: verdict.Refused{Reason: notCreated}}
	}
	if err := t.ports.Poster.Post(ctx, id, body); err != nil {
		return fmt.Errorf(threadsFailure, "post", err)
	}
	return nil
}
