package thread

import (
	"go.bytecodealliance.org/cm"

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

func someValues(values *string) cm.Option[types.JSON] {
	if values == nil {
		return cm.None[types.JSON]()
	}
	return cm.Some(types.JSON(*values))
}
