package inputline

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

type Line interface {
	Vacant(
		ctx context.Context,
		sessionID string,
		d *mapping.AliasDescriptor,
	) error
	Free(
		ctx context.Context,
		sessionID string,
		d *mapping.AliasDescriptor,
	) error
	Submit(
		ctx context.Context,
		sessionID string,
		d *mapping.AliasDescriptor,
	) error
}
