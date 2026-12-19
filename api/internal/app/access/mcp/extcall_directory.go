package mcp

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type ExtcallDirectory interface {
	Standing(
		ctx context.Context,
		id extension.ID,
	) (
		ExtcallStanding,
		error,
	)
}
