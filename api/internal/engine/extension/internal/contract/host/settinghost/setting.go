package settinghost

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
)

type Settings interface {
	Get(
		ctx context.Context,
		key string,
	) (
		result *string,
		err error,
	)
}
type settings struct {
	owner  domain.ExtensionID
	reader port.SettingReader
}

func New(
	owner domain.ExtensionID,
	reader port.SettingReader,
) Settings {
	return &settings{owner: owner, reader: reader}
}

func (s *settings) Get(
	ctx context.Context,
	key string,
) (
	result *string,
	err error,
) {
	parsed, owned := s.ownKey(key)
	if !owned {
		return nil, nil
	}
	spaceID := ""
	if built, bound := bound.Bound(ctx); bound {
		spaceID = built.SpaceID
	}
	value, found, err := s.reader.Get(ctx, parsed, spaceID)
	if err != nil {
		return nil, fmt.Errorf("settings: get %s: %w", key, err)
	}
	if !found {
		return nil, nil
	}
	return &value.Raw, nil
}

func (s *settings) ownKey(
	key string,
) (
	parsed setting.Key,
	owned bool,
) {
	parsed, err := setting.ParseKey(key)
	return parsed, err == nil && parsed.OwnedBy(s.owner)
}
