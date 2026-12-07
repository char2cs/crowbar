package setting

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/setting/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/setting/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

type settings struct {
	rows store.Settings
}

func (s settings) Get(
	ctx context.Context,
	key domainsetting.Key,
	space string,
) (
	*domainsetting.Value,
	error,
) {
	return s.rows.ByKey(ctx, key, space)
}

func (s settings) ListByPrefix(
	ctx context.Context,
	id domain.ExtensionID,
) (
	[]domainsetting.Value,
	error,
) {
	return s.rows.ByPrefix(ctx, id.String())
}

func (s settings) Set(
	ctx context.Context,
	value domainsetting.Value,
) error {
	return command.Set(ctx, s.rows, value)
}

func (s settings) Delete(
	ctx context.Context,
	key domainsetting.Key,
) error {
	return command.Delete(ctx, s.rows, key)
}
