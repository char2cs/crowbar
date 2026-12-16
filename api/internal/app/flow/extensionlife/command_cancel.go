package extensionlife

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type CommandCancel interface {
	Cancel(
		ctx context.Context,
		id domain.ExtensionID,
	) error
}
