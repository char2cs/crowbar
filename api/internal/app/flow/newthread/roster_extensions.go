package newthread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type RosterExtensions interface {
	DeclaresFooter(
		ctx context.Context,
		extension extension.ID,
	) (
		bool,
		error,
	)
	Footers(
		ctx context.Context,
	) (
		[]extension.ID,
		error,
	)
}
