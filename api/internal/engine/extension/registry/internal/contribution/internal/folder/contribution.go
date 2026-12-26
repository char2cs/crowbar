package folder

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

type Contribution struct {
	Owner       bool
	Rename      string
	Icon        string
	IconSources []IconSource
	Remove      string
}

func From(
	declared manifest.FolderContribution,
) Contribution {
	return Contribution{
		Owner:       declared.Owner,
		Rename:      declared.Rename,
		Icon:        declared.Icon,
		IconSources: check.Each(declared.IconSources, iconSourceFrom),
		Remove:      declared.Remove,
	}
}

func iconSourceFrom(
	declared manifest.IconSource,
) IconSource {
	return IconSource{ID: declared.ID, Label: declared.Label, Icon: declared.Icon}
}
