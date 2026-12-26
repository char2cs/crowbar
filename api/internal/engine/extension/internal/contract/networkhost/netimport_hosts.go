package networkhost

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type NetimportHosts interface {
	Hosts(
		ctx context.Context,
		extension extension.ID,
	) (
		[]string,
		error,
	)
}
