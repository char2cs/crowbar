package extensionlife

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type CommandCancel interface {
	Cancel(
		ctx context.Context,
		id extension.ID,
	) error
}
