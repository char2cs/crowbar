package folder

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

type Contribution struct {
	Owner       bool         `yaml:"owner"`
	Rename      string       `yaml:"rename"`
	Icon        string       `yaml:"icon"`
	IconSources []IconSource `yaml:"icon-sources"`
	Remove      string       `yaml:"remove"`
}

func Check(contribution Contribution) error {
	sources := contribution.IconSources
	key := refuse.Member(refuse.Member(refuse.KeyContrib, "folders"), "icon-sources")
	ids := make([]string, 0, len(sources))
	for index, source := range sources {
		err := refuse.Fields(
			refuse.Required{Key: refuse.Indexed(key, index, "id"), Value: source.ID},
			refuse.Required{Key: refuse.Indexed(key, index, "label"), Value: source.Label},
			refuse.Required{Key: refuse.Indexed(key, index, "icon"), Value: source.Icon},
		)
		if err != nil {
			return err
		}
		ids = append(ids, source.ID)
	}
	return refuse.Duplicate(key, ids)
}
