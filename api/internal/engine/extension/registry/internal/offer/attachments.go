package offer

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func attachmentType(
	declared manifest.AttachmentType,
) contribution.AttachmentType {
	return contribution.AttachmentType{
		ID:    declared.ID,
		Title: declared.Title,
		Icon:  declared.Icon,
		Mime:  declared.Mime,
		Open:  declared.Open,
	}
}

func blockRenderer(
	declared manifest.BlockRenderer,
) contribution.BlockRenderer {
	return contribution.BlockRenderer{Lang: declared.Lang, Entry: declared.Entry}
}
