package thread

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
)

func encodeSpec(spec Spec) types.ThreadSpec {
	return types.ThreadSpec{
		SpaceID:  spec.SpaceID,
		Folder:   types.FolderKey(spec.Folder),
		Prompt:   some(spec.Prompt),
		Provider: some(spec.Provider),
	}
}

func some(value *string) cm.Option[string] {
	if value == nil {
		return cm.None[string]()
	}
	return cm.Some(*value)
}

func someValues(values *string) cm.Option[types.JSON] {
	if values == nil {
		return cm.None[types.JSON]()
	}
	return cm.Some(types.JSON(*values))
}
