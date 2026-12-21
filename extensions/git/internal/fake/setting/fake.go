package setting

import (
	"go.bytecodealliance.org/cm"

	witsettings "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/settings"
	hostsetting "github.com/char2cs/crowbar/extensions/git/internal/host/setting"
)

type Fake struct {
	values map[string]string
}

func NewSettings() *Fake {
	return &Fake{values: map[string]string{}}
}

func (s *Fake) Put(
	key string,
	value string,
) {
	s.values[key] = value
}

func (s *Fake) Get(key string) (
	value string,
	found bool,
) {
	value, found = s.values[key]
	return value, found
}

func Table(source *Fake) hostsetting.Imports {
	return hostsetting.Imports{
		Get: func(key string) cm.Option[witsettings.JSON] {
			value, found := source.Get(key)
			if !found {
				return cm.None[witsettings.JSON]()
			}
			return cm.Some(witsettings.JSON(value))
		},
	}
}
