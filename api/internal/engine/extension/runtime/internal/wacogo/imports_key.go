package wacogo

import "context"

type importsKey struct{}

func WithImports(
	ctx context.Context,
	imports Imports,
) (
	bound context.Context,
) {
	return context.WithValue(ctx, importsKey{}, imports)
}

func importsFrom(ctx context.Context) (imports Imports) {
	imports, _ = ctx.Value(importsKey{}).(Imports)
	return imports
}
