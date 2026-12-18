package loghost

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Status interface {
	Replace(
		ctx context.Context,
		owner domain.ExtensionID,
		lines []StatusLine,
	) error
}
