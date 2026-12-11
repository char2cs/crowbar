package extensionlife

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type CommandSecrets interface {
	Purge(
		ctx context.Context,
		id domain.ExtensionID,
	) error
}
