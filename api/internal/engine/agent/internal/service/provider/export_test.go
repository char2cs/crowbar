package provider

import "context"

func SlashError(
	ctx context.Context,
	err error,
) error {
	return slashError(ctx, err)
}
