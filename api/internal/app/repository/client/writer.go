package client

import (
	"context"
	"errors"
	"time"

	domainclient "github.com/char2cs/crowbar/api/internal/domain/client"
)

var ErrNotFound = errors.New("repository/client: client not found")

type Writer interface {
	Save(
		ctx context.Context,
		c domainclient.Client,
	) error
	Revoke(
		ctx context.Context,
		id string,
		at time.Time,
	) error
	Touch(
		ctx context.Context,
		id string,
		at time.Time,
	) error
}
