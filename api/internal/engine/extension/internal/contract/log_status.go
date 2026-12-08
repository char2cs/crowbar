package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type LogStatus interface {
	Replace(
		ctx context.Context,
		owner domain.ExtensionID,
		lines []LogStatusLine,
	) error
}
