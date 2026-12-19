package setting

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/app/repository/setting/internal/command"
	"github.com/char2cs/crowbar/api/internal/app/repository/setting/internal/store"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

type Values struct {
	rows store.Settings
}

func (s *Values) Get(
	ctx context.Context,
	key domainsetting.Key,
	space string,
) (
	*domainsetting.Value,
	error,
) {
	return s.rows.ByKey(ctx, key, space)
}

func (s *Values) ListByPrefix(
	ctx context.Context,
	id extension.ID,
) (
	[]domainsetting.Value,
	error,
) {
	return s.rows.ByPrefix(ctx, id.String())
}

func (s *Values) Set(
	ctx context.Context,
	value domainsetting.Value,
) error {
	return command.Set(ctx, s.rows, value)
}

func (s *Values) Delete(
	ctx context.Context,
	key domainsetting.Key,
) error {
	return command.Delete(ctx, s.rows, key)
}
