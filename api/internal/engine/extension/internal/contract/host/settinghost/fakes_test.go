package settinghost_test

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const SpaceID = "space-1"

const SpaceRoot = "/work"

func Ptr[T any](value T) *T { return &value }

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

func CallContext() context.Context {
	return bound.Bind(context.Background(), model.Context{SpaceID: "space-1", SpaceRoot: "/work", TraceID: "trace-1"})
}

const Owner domain.ExtensionID = "git"
