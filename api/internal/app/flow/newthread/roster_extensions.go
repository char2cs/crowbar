package newthread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type RosterExtensions interface {
	DeclaresFooter(
		ctx context.Context,
		extension domain.ExtensionID,
	) (
		bool,
		error,
	)
	Footers(
		ctx context.Context,
	) (
		[]domain.ExtensionID,
		error,
	)
}
