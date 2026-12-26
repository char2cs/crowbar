package auth

import (
	"context"
	"fmt"

	domainclient "github.com/char2cs/crowbar/api/internal/domain/client"
)

type ClientLister interface {
	List(
		ctx context.Context,
	) (
		clients []domainclient.Client,
		err error,
	)
}

func lookup(
	ctx context.Context,
	clients ClientLister,
	tokenHash string,
) (
	client *domainclient.Client,
	err error,
) {
	if tokenHash == "" {
		return nil, nil
	}
	all, err := clients.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("auth: list clients: %w", err)
	}
	for _, candidate := range all {
		if candidate.Admits(tokenHash) {
			return &candidate, nil
		}
	}
	return nil, nil
}
