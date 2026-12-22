package codec

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/state"
)

func EncodeSpec(spec state.Spec) types.ThreadSpec {
	return types.ThreadSpec{
		SpaceID:  spec.SpaceID,
		Folder:   types.FolderKey(spec.Folder),
		Prompt:   host.Some(spec.Prompt),
		Provider: host.Some(spec.Provider),
	}
}
