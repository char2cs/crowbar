package threadwire

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func ModelThreadSpec(
	wired wittypes.ThreadSpec,
) (
	spec threadview.ThreadSpec,
) {
	return threadview.ThreadSpec{
		SpaceID:  wired.SpaceId,
		Folder:   model.FolderKey(wired.Folder),
		Prompt:   text(wired.Prompt),
		Provider: text(wired.Provider),
	}
}

func text(
	present *string,
) (
	value string,
) {
	if present == nil {
		return ""
	}
	return *present
}
