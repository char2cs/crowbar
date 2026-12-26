package attachment

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func TypeFrom(
	declared manifest.AttachmentType,
) Type {
	return Type{
		ID:    declared.ID,
		Title: declared.Title,
		Icon:  declared.Icon,
		Mime:  declared.Mime,
		Open:  declared.Open,
	}
}

func RendererFrom(
	declared manifest.BlockRenderer,
) BlockRenderer {
	return BlockRenderer{Lang: declared.Lang, Entry: declared.Entry}
}
