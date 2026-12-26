package setting

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

type Store interface {
	ListByPrefix(
		ctx context.Context,
		id extension.ID,
	) (
		[]domainsetting.Value,
		error,
	)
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
