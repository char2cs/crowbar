package installation

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const acceptFailure = "extensionlife: accept %s: %w"

func (l *install) Accept(
	ctx context.Context,
	id extension.ID,
	decision registry.Decision,
) error {
	if err := l.cancel.Cancel(ctx, id); err != nil {
		return fmt.Errorf(acceptFailure, id, err)
	}
	if err := l.packages.Accept(ctx, id, decision); err != nil {
		return fmt.Errorf(acceptFailure, id, err)
	}
	return nil
}
