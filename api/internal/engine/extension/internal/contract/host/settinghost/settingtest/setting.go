package settingtest

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/setting"
)

type FakeSettings struct {
	Values  map[setting.Key]string
	Asked   []string
	Failure error
}

func (f *FakeSettings) Get(
	_ context.Context,
	key setting.Key,
	spaceID string,
) (
	value setting.Value,
	found bool,
	err error,
) {
	f.Asked = append(f.Asked, string(key)+"@"+spaceID)
	raw, found := f.Values[key]
	return setting.Value{Key: key, Space: spaceID, Raw: raw}, found, f.Failure
}
