package pairing

import (
	"context"
	"time"

	domainclient "github.com/char2cs/crowbar/api/internal/domain/client"
)

type ClientWriter interface {
	Save(
		ctx context.Context,
		c domainclient.Client,
	) error
	Revoke(
		ctx context.Context,
		id string,
		at time.Time,
	) error
}
