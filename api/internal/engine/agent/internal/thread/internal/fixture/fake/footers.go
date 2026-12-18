package fake

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Footers map[domain.ExtensionID]bool

func (f Footers) DeclaresFooter(
	_ context.Context,
	extension domain.ExtensionID,
) (
	bool,
	error,
) {
	return f[extension], nil
}
