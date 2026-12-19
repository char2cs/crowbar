package codec

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/internal/state"
	"github.com/char2cs/crowbar/extensions/git/internal/host/wit"
)

func EncodeSpec(spec state.Spec) types.ThreadSpec {
	return types.ThreadSpec{
		SpaceID:  spec.SpaceID,
		Folder:   types.FolderKey(spec.Folder),
		Prompt:   wit.Some(spec.Prompt),
		Provider: wit.Some(spec.Provider),
	}
}
