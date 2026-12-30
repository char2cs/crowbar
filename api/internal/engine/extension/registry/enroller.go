package registry

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension/bundle"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
)

type Enroller interface {
	Enroll(
		ctx context.Context,
		unpacked unpack.Result,
		member bundle.Entry,
	) error
}
