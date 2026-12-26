package scope

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

func With(
	ctx context.Context,
	imports wit.Imports,
) (
	bound context.Context,
) {
	return context.WithValue(ctx, importsKey{}, imports)
}

func From(ctx context.Context) (imports wit.Imports) {
	imports, _ = ctx.Value(importsKey{}).(wit.Imports)
	return imports
}
