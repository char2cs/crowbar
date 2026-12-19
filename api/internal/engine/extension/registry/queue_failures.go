package registry

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

func (r *Registry) Fail(
	ctx context.Context,
	id extension.ID,
	reason string,
) error {
	r.writer.Lock()
	defer r.writer.Unlock()
	return r.records.Fail(ctx, id, reason)
}
