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
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/witconv"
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

type Operations struct {
	owner extension.ID
	ports OperationsPorts
}

func NewOperations(
	owner extension.ID,
	ports OperationsPorts,
) *Operations {
	return &Operations{owner: owner, ports: ports}
}

func (o *Operations) Start(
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
		Folder: model.FolderKey(witconv.Text(folder)),
		Thread: thread.ID(witconv.Text(threadRef)),
	})
	return witconv.ImportResult(started, err), nil
}

func (o *Operations) start(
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
