package client

import (
	"context"

	domainclient "github.com/char2cs/crowbar/api/internal/domain/client"
)

type Reader interface {
	FindByKey(
		ctx context.Context,
		id string,
	) (
		*domainclient.Client,
		error,
	)
	FindByTokenHash(
		ctx context.Context,
		tokenHash string,
	) (
		*domainclient.Client,
		error,
	)
	List(ctx context.Context) ([]domainclient.Client, error)
}
