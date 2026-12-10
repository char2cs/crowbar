package offer

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func folders(
	declared manifest.FolderContribution,
) contribution.Folders {
	return contribution.Folders{
		Owner:       declared.Owner,
		Rename:      declared.Rename,
		Icon:        declared.Icon,
		IconSources: each(declared.IconSources, iconSource),
		Remove:      declared.Remove,
	}
}

func iconSource(
	declared manifest.IconSource,
) contribution.IconSource {
	return contribution.IconSource{ID: declared.ID, Label: declared.Label, Icon: declared.Icon}
}
