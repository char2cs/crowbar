package extensionlife

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type QueueFailures interface {
	Fail(
		ctx context.Context,
		id extension.ID,
		reason string,
	) error
}
