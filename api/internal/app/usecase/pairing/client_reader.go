package pairing

import (
	"context"

	domainclient "github.com/char2cs/crowbar/api/internal/domain/client"
)

type ClientReader interface {
	List(
		ctx context.Context,
	) (
		clients []domainclient.Client,
		err error,
	)
}
