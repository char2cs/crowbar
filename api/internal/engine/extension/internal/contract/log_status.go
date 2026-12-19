package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type LogStatus interface {
	Replace(
		ctx context.Context,
		owner extension.ID,
		lines []LogStatusLine,
	) error
}
