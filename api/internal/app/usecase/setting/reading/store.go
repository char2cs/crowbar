package reading

import (
	"context"

	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

type Store interface {
	Get(
		ctx context.Context,
		key domainsetting.Key,
		space string,
	) (
		value *domainsetting.Value,
		err error,
	)
}
