package descriptor

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type Descriptor interface {
	Descriptors(
		ctx context.Context,
	) (
		reports []descriptor.Report,
		err error,
	)
	UploadDescriptor(
		ctx context.Context,
		raw []byte,
	) (
		id string,
		err error,
	)
	RemoveDescriptor(
		ctx context.Context,
		id string,
	) error
}
