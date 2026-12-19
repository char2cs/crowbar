package extensionlife

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type CommandSecrets interface {
	Purge(
		ctx context.Context,
		id extension.ID,
	) error
}
