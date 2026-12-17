package contribution

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func attachmentType(
	declared manifest.AttachmentType,
) AttachmentType {
	return AttachmentType{
		ID:    declared.ID,
		Title: declared.Title,
		Icon:  declared.Icon,
		Mime:  declared.Mime,
		Open:  declared.Open,
	}
}

func blockRenderer(
	declared manifest.BlockRenderer,
) BlockRenderer {
	return BlockRenderer{Lang: declared.Lang, Entry: declared.Entry}
}
