package constrainthost

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/constraintport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/witresult"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witconstraints "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/constraints"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const (
	folderTargetOnly = "constraints apply to folder targets only"
	undeclaredOp     = "%s is not listed in contributes.constraints"
	writeNotCovered  = "file-write deny needs an allocated path or an approved fs grant"
)

type constraints struct {
	owner extension.ID
	ports constraintport.ConstraintsPorts
}

func New(
	owner extension.ID,
	ports constraintport.ConstraintsPorts,
) witconstraints.Host {
	return &constraints{owner: owner, ports: ports}
}

func (c *constraints) Set(
	ctx context.Context,
	target wittypes.Target,
	rules []wittypes.Constraint,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return witresult.SettledUnit(c.set(ctx, target, rules)), nil
}

func (c *constraints) Clear(
	ctx context.Context,
	target wittypes.Target,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return witresult.SettledUnit(c.clear(ctx, target)), nil
}

func (c *constraints) set(
	ctx context.Context,
	target wittypes.Target,
	rules []wittypes.Constraint,
) (
	err error,
) {
	owned, built, err := c.owned(ctx, target)
	if err != nil {
		return err
	}
	converted := make([]constraint.Rule, 0, len(rules))
	for _, rule := range rules {
		next := convertConstraint(rule)
		if !c.ports.Declared.Constrains(c.owner, string(next.On)) {
			return verdict.Denied{Denial: verdict.Refuse(fmt.Sprintf(undeclaredOp, next.On))}
		}
		if err = c.admitWrite(ctx, built, owned, next); err != nil {
			return err
		}
		converted = append(converted, next)
	}
	return c.ports.Store.Set(ctx, c.owner.String(), owned.ID, converted)
}

func (c *constraints) clear(
	ctx context.Context,
	target wittypes.Target,
) (
	err error,
) {
	owned, _, err := c.owned(ctx, target)
	if err != nil {
		return err
	}
	return c.ports.Store.Clear(ctx, c.owner.String(), owned.ID)
}

func (c *constraints) owned(
	ctx context.Context,
	target wittypes.Target,
) (
	owned folder.Folder,
	built model.Context,
	err error,
) {
	named, isFolder := target.(wittypes.TargetFolder)
	if !isFolder {
		return folder.Folder{}, built, fault.Invalid{Reason: folderTargetOnly}
	}
	built, inCall := bound.Bound(ctx)
	if !inCall {
		return folder.Folder{}, built, fault.Failed{Reason: bound.NoCallContext}
	}
	owned, err = constraintport.OwnedFolder(ctx, c.ports.Folders, c.owner, built.SpaceID, named.Value)
	return owned, built, err
}

func (c *constraints) admitWrite(
	ctx context.Context,
	built model.Context,
	owned folder.Folder,
	rule constraint.Rule,
) (
	err error,
) {
	if rule.On != constraint.FileWrite || rule.Effect != constraint.Deny {
		return nil
	}
	path := owned.Path
	if path == "" {
		path = built.SpaceRoot
	}
	covered, err := c.ports.Cover.Covers(ctx, c.owner, built.SpaceID, path)
	if err != nil {
		return err
	}
	if !covered {
		return verdict.Denied{Denial: verdict.Refuse(writeNotCovered)}
	}
	return nil
}
