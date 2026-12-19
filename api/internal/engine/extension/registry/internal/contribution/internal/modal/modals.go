package modal

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest"
)

func From(
	declared manifest.Modal,
) Declaration {
	return Declaration{
		ID:     declared.ID,
		Title:  declared.Title,
		Entry:  declared.Entry,
		Size:   declared.Size,
		Params: declared.Params,
	}
}
