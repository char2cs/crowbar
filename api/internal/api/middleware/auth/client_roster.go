package auth

import (
	"context"
	"fmt"
	"time"

	domainclient "github.com/char2cs/crowbar/api/internal/domain/client"
)

type ClientRoster interface {
	List(
		ctx context.Context,
	) (
		clients []domainclient.Client,
		err error,
	)
	Revoke(
		ctx context.Context,
		id string,
		at time.Time,
	) error
}

func lookup(
	ctx context.Context,
	clients ClientRoster,
	tokenHash string,
) (
	client *domainclient.Client,
	outdated []domainclient.Client,
	err error,
) {
	if tokenHash == "" {
		return nil, nil, nil
	}
	all, err := clients.List(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("auth: list clients: %w", err)
	}
	for _, candidate := range all {
		if candidate.Admits(tokenHash) {
			return &candidate, candidate.Outdated(all), nil
		}
	}
	return nil, nil, nil
}
