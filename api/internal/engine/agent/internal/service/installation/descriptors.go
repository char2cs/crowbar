package installation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type Descriptors interface {
	Descriptors(
		ctx context.Context,
	) (
		[]descriptor.Report,
		error,
	)
	UploadDescriptor(
		ctx context.Context,
		raw []byte,
	) (
		string,
		error,
	)
	RemoveDescriptor(
		ctx context.Context,
		id string,
	) error
}
