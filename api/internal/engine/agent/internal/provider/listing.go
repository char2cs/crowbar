package provider

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type Listing interface {
	List(
		ctx context.Context,
		accept func(raw []byte) bool,
	) (
		[]*descriptor.Descriptor,
		error,
	)
}
