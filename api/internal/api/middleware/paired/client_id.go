package paired

import "context"

const localClient = "local"

func ClientID(
	ctx context.Context,
) string {
	caller, remote := From(ctx)
	if !remote {
		return localClient
	}
	return caller.ID
}
