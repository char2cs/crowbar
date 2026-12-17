package manager

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/semtok"
)

type Restorer interface {
	SemanticTokens() semtok.Support
	Replay(
		ctx context.Context,
	) error
}
