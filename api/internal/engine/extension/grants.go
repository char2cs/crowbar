package extension

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func (e *Extension) Grants(
	ctx context.Context,
	id extension.ID,
) (
	grants []registry.Grant,
	err error,
) {
	return e.registry.Grants().List(ctx, id)
}

func (e *Extension) Approve(
	ctx context.Context,
	grantID string,
	decision registry.Decision,
) error {
	return e.registry.Grants().Approve(ctx, grantID, decision)
}

func (e *Extension) Revoke(
	ctx context.Context,
	grantID string,
	decision registry.Decision,
) error {
	id, err := e.registry.Grants().Owner(grantID)
	if err != nil {
		return err
	}
	if err = e.registry.Grants().Revoke(ctx, grantID, decision); err != nil {
		return err
	}
	return e.Drain(ctx, id)
}
