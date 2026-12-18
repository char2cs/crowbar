package constrainthost

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/outcome"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/ownership"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint/ruleset"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const (
	folderTargetOnly = "constraints apply to folder targets only"
	writeNotCovered  = "file-write deny needs an allocated path or an approved fs grant"
)

type Constraints interface {
	Set(
		ctx context.Context,
		target runtime.Target,
		rules []runtime.Constraint,
	) (
		result runtime.Result[runtime.Unit, runtime.Error],
		err error,
	)
	Clear(
		ctx context.Context,
		target runtime.Target,
	) (
		result runtime.Result[runtime.Unit, runtime.Error],
		err error,
	)
}
type constraints struct {
	owner domain.ExtensionID
	ports Ports
}

func New(
	owner domain.ExtensionID,
	ports Ports,
) Constraints {
	return &constraints{owner: owner, ports: ports}
}

func (c *constraints) Set(
	ctx context.Context,
	target runtime.Target,
	rules []runtime.Constraint,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	return outcome.SettledUnit(c.set(ctx, target, rules)), nil
}

func (c *constraints) Clear(
	ctx context.Context,
	target runtime.Target,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	return outcome.SettledUnit(c.clear(ctx, target)), nil
}

func (c *constraints) set(
	ctx context.Context,
	target runtime.Target,
	rules []runtime.Constraint,
) (
	err error,
) {
	owned, built, err := c.owned(ctx, target)
	if err != nil {
		return err
	}
	converted := make([]ruleset.Rule, 0, len(rules))
	for _, rule := range rules {
		next := convertConstraint(rule)
		if err = c.admitWrite(ctx, built, owned, next); err != nil {
			return err
		}
		converted = append(converted, next)
	}
	return c.ports.Store.Set(ctx, c.owner.String(), owned.ID, converted)
}

func (c *constraints) clear(
	ctx context.Context,
	target runtime.Target,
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
	target runtime.Target,
) (
	owned folder.Folder,
	built model.Context,
	err error,
) {
	named, isFolder := target.(runtime.TargetFolder)
	if !isFolder {
		return folder.Folder{}, built, fault.Invalid{Reason: folderTargetOnly}
	}
	built, err = bound.Required(ctx)
	if err != nil {
		return folder.Folder{}, built, err
	}
	owned, err = ownership.OwnedFolder(ctx, c.ports.Folders, c.owner, built.SpaceID, named.Value)
	return owned, built, err
}

func (c *constraints) admitWrite(
	ctx context.Context,
	built model.Context,
	owned folder.Folder,
	rule ruleset.Rule,
) (
	err error,
) {
	if rule.On != ruleset.FileWrite || rule.Effect != ruleset.Deny {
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
		return verdict.Denied{Denial: verdict.Refused{Reason: writeNotCovered}}
	}
	return nil
}
