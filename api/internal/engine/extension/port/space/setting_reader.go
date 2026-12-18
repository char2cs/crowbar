package space

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/setting"
)

type SettingReader interface {
	Get(
		ctx context.Context,
		key setting.Key,
		spaceID string,
	) (
		value setting.Value,
		found bool,
		err error,
	)
}
