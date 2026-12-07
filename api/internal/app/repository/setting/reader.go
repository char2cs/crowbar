package setting

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

type Reader interface {
	Get(
		ctx context.Context,
		key domainsetting.Key,
		space string,
	) (
		*domainsetting.Value,
		error,
	)
	ListByPrefix(
		ctx context.Context,
		id domain.ExtensionID,
	) (
		[]domainsetting.Value,
		error,
	)
}
