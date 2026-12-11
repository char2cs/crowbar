package extensionlife

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type QueueFailures interface {
	Fail(
		ctx context.Context,
		id domain.ExtensionID,
		reason string,
	) error
}
