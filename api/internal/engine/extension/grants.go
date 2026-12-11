package extension

import (
	"context"
	"strings"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const grantIDSeparator = ":"

func (e *Extension) Grants(
	ctx context.Context,
	id domain.ExtensionID,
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
	if err := e.registry.Grants().Revoke(ctx, grantID, decision); err != nil {
		return err
	}
	owner, _, _ := strings.Cut(grantID, grantIDSeparator)
	id, err := domain.NewExtensionID(owner)
	if err != nil {
		return err
	}
	return e.Drain(ctx, id)
}
