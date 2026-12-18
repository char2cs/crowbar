package networkhost

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Hosts interface {
	Hosts(
		ctx context.Context,
		extension domain.ExtensionID,
	) (
		[]string,
		error,
	)
}
