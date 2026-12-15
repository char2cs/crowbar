package thread

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/lift"
)

func encodeSpec(spec Spec) types.ThreadSpec {
	return types.ThreadSpec{
		SpaceID:  spec.SpaceID,
		Folder:   types.FolderKey(spec.Folder),
		Prompt:   lift.Some(spec.Prompt),
		Provider: lift.Some(spec.Provider),
	}
}
