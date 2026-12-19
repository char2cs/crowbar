package extensionlife

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

type CommandSettings interface {
	ListByPrefix(
		ctx context.Context,
		id extension.ID,
	) (
		[]domainsetting.Value,
		error,
	)
	Delete(
		ctx context.Context,
		key domainsetting.Key,
	) error
}
