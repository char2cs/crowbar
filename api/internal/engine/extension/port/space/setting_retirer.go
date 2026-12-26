package space

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
)

type SettingRetirer interface {
	Retire(
		ctx context.Context,
		id extension.ID,
		dropped []setting.Key,
		retyped []setting.Key,
	) error
}
