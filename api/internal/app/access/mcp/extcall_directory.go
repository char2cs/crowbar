package mcp

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type ExtcallDirectory interface {
	Standing(
		ctx context.Context,
		id domain.ExtensionID,
	) (
		ExtcallStanding,
		error,
	)
}
