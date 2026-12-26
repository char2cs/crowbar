package setting

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/repository/setting/internal/store"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

type ExtensionSettings struct {
	rows store.Settings
}

func (s *ExtensionSettings) Get(
	ctx context.Context,
	key domainsetting.Key,
	spaceID string,
) (
	value domainsetting.Value,
	found bool,
	err error,
) {
	row, err := s.rows.ByKey(ctx, key, spaceID)
	if err != nil {
		return domainsetting.Value{}, false, err
	}
	if row == nil || row.Reset {
		return domainsetting.Value{}, false, nil
	}
	return *row, true, nil
}
