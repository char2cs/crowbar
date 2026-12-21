package threadhost

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/operationhost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/processgate"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/threadport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/wire"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	threadsFailure = "contract: threads %s: %w"
	needsSpace     = "a Space is required"
	notOwnedFolder = "the folder is not one this extension owns"
	outOfScope     = "the thread is outside what this extension may reach"

	startRefusal  = "agents:start needs a call chain rooted in a user or agent action"
	deleteRefusal = "threads.delete needs a call chain rooted in a user action"
)

type Threads struct {
	owner extension.ID
	gate  *processgate.ProcessGate
	ports threadport.ThreadsPorts
}

func NewThreads(
	owner extension.ID,
	gate *processgate.ProcessGate,
	ports threadport.ThreadsPorts,
) *Threads {
	return &Threads{owner: owner, gate: gate, ports: ports}
}

func (t *Threads) authorize(
	ctx context.Context,
	admits func(model.Context) bool,
	refusal string,
) (
	call model.Context,
	err error,
) {
	call, err = operationhost.BoundCall(ctx)
	if err != nil {
		return model.Context{}, err
	}
	if !admits(call) {
		return call, verdict.Denied{Denial: verdict.Refused{Reason: refusal}}
	}
	_, err = t.gate.Require(ctx, registry.AgentsStartCapability)
	return call, err
}

func (t *Threads) requireOwned(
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

func (t *Threads) sits(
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

func (t *Threads) holds(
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
	return kind == origin.KindUser || kind == origin.KindAgent
}

func startsFromUser(
	call model.Context,
) bool {
	return call.Origin.IsUser()
}

func inMigrate(
	call model.Context,
) bool {
	return call.Origin.Kind() == origin.KindEvent && call.Origin.Name() == scope.MigrateOrigin
}

func movesFrom(
	call model.Context,
) bool {
	return startsFromUserOrAgent(call) || inMigrate(call)
}
