package setting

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
	Set(
		ctx context.Context,
		value domainsetting.Value,
	) error
	Delete(
		ctx context.Context,
		key domainsetting.Key,
	) error
}
