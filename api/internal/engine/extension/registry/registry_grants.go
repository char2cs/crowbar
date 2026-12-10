package registry

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func (r *Registry) Grants() *Grants {
	return r.grants
}

func (r *Registry) Hosts(
	ctx context.Context,
	id domain.ExtensionID,
) (
	[]string,
	error,
) {
	return r.grants.Hosts(ctx, id)
}
