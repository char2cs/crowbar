package operationhost

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/witresult"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witoperations "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/operations"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const (
	startImport     = "operations.start"
	startFailure    = "contract: operations start %s: %w"
	kindNeedsPrefix = "the kind must be <extension-id>.<name>"
)

type operations struct {
	owner extension.ID
	ports OperationsPorts
}

func New(
	owner extension.ID,
	ports OperationsPorts,
) witoperations.Host {
	return &operations{owner: owner, ports: ports}
}

func (o *operations) Start(
	ctx context.Context,
	kind string,
	label string,
	folder *string,
	threadRef *string,
) (
	result witabi.Result[witoperations.Operation, wittypes.Error],
	err error,
) {
	started, err := o.start(ctx, operationsStart{
		Kind:   operation.Kind(kind),
		Label:  label,
		Folder: model.FolderKey(text(folder)),
		Thread: thread.ID(text(threadRef)),
	})
	return witresult.ImportResult(started, err), nil
}

func (o *operations) start(
	ctx context.Context,
	args operationsStart,
) (
	started witoperations.Operation,
	err error,
) {
	call, err := BoundCall(ctx)
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(args.Kind.String(), o.owner.String()+".") || len(args.Kind) == len(o.owner)+1 {
		return nil, fault.Invalid{Reason: kindNeedsPrefix}
	}
	encoded, err := json.Marshal(args)
	if err != nil {
		return nil, fault.Failed{Reason: err.Error()}
	}
	id, err := o.ports.Call.Writes(ctx).Create(ctx, startImport, encoded, func(
		ctx context.Context,
	) (
		[]byte,
		error,
	) {
		opened, openErr := o.ports.Starter.Start(ctx, o.owner, call.SpaceID, args.Kind, args.Label, args.Folder, args.Thread, call.Origin)
		return []byte(opened), openErr
	})
	if err != nil {
		return nil, fmt.Errorf(startFailure, args.Kind, err)
	}
	o.ports.Call.RecordOperation(ctx, string(id))
	return &operationHandle{id: string(id), ports: o.ports}, nil
}

func BoundCall(
	ctx context.Context,
) (
	call model.Context,
	err error,
) {
	call, found := bound.Bound(ctx)
	if !found {
		return model.Context{}, fault.Failed{Reason: bound.NoCallContext}
	}
	return call, nil
}

func text(
	present *string,
) (
	value string,
) {
	if present == nil {
		return ""
	}
	return *present
}
