package contribution

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func modal(
	declared manifest.Modal,
) Modal {
	return Modal{
		ID:     declared.ID,
		Title:  declared.Title,
		Entry:  declared.Entry,
		Size:   declared.Size,
		Params: declared.Params,
	}
}
