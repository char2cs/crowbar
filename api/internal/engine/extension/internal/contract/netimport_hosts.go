package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type NetimportHosts interface {
	Hosts(
		ctx context.Context,
		extension domain.ExtensionID,
	) (
		[]string,
		error,
	)
}
