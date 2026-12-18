package settingtest

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/setting"
)

func NewSettings(
	values map[setting.Key]string,
	failure error,
) *fakeSettings {
	return &fakeSettings{Values: values, Failure: failure}
}

type fakeSettings struct {
	Values  map[setting.Key]string
	Asked   []string
	Failure error
}

func (f *fakeSettings) Get(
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
