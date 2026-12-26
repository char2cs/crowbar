package pairing

import (
	"context"
	"time"

	domainclient "github.com/char2cs/crowbar/api/internal/domain/client"
)

type Clients interface {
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
