package registry

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func (r *Registry) Fail(
	ctx context.Context,
	id domain.ExtensionID,
	reason string,
) error {
	r.writer.Lock()
	defer r.writer.Unlock()
	return r.records.Fail(ctx, id, reason)
}
