package contract

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/space"
)

type Settings struct {
	owner  domain.ExtensionID
	reader space.SettingReader
}

func NewSettings(
	owner domain.ExtensionID,
	reader space.SettingReader,
) *Settings {
	return &Settings{owner: owner, reader: reader}
}

func (s *Settings) Get(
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
	if built, bound := Bound(ctx); bound {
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

func (s *Settings) ownKey(
	key string,
) (
	parsed setting.Key,
	owned bool,
) {
	parsed, err := setting.ParseKey(key)
	return parsed, err == nil && parsed.OwnedBy(s.owner)
}
