package contract

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type InteropGrants interface {
	Check(
		ctx context.Context,
		extension domain.ExtensionID,
		capability string,
	) error
}
