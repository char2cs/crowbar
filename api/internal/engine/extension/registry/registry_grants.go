package registry

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

func (r *Registry) Grants() *Grants {
	return r.grants
}

func (r *Registry) Hosts(
	ctx context.Context,
	id extension.ID,
) (
	[]string,
	error,
) {
	return r.grants.Hosts(ctx, id)
}
