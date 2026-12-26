package writing

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

type Retirer interface {
	Retire(
		ctx context.Context,
		id extension.ID,
		dropped []domainsetting.Key,
		retyped []domainsetting.Key,
	) error
}
