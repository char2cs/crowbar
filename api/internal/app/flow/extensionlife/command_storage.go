package extensionlife

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type CommandStorage interface {
	Purge(
		ctx context.Context,
		id domain.ExtensionID,
	) error
}
