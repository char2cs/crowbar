package host

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/semtok"
)

type restorer interface {
	SemanticTokens() semtok.Support
	Replay(
		ctx context.Context,
	) error
}
