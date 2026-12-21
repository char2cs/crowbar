package writing

import (
	"context"

	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

type Store interface {
	Set(
		ctx context.Context,
		value domainsetting.Value,
	) error
	Delete(
		ctx context.Context,
		key domainsetting.Key,
	) error
}
