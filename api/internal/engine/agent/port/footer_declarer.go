package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type FooterDeclarer interface {
	DeclaresFooter(
		ctx context.Context,
		extension extension.ID,
	) (
		bool,
		error,
	)
}
