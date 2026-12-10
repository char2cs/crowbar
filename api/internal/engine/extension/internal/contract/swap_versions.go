package contract

import "github.com/char2cs/crowbar/api/internal/domain"

type SwapVersions interface {
	Rollback(
		extension domain.ExtensionID,
	) error
}
