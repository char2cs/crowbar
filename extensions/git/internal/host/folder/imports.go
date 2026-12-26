package folder

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	witfolders "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/folders"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
)

type Imports struct {
	Release handover.Release
	Upsert  func(
		spec types.FolderSpec,
		expectedRev cm.Option[uint64],
	) cm.Result[witfolders.FolderShape, types.Folder, types.Error]
	Remove func(
		spaceID string,
		key types.FolderKey,
	) cm.Result[types.Error, struct{}, types.Error]
	List         func(spaceID string) cm.Result[witfolders.ErrorShape, cm.List[types.Folder], types.Error]
	AllocatePath func(
		spaceID string,
		hint string,
	) cm.Result[witfolders.ErrorShape, string, types.Error]
	PutIcon           func(image cm.List[uint8]) cm.Result[witfolders.ErrorShape, string, types.Error]
	SetIgnorePatterns func(
		spaceID string,
		key types.FolderKey,
		patterns cm.List[string],
	) cm.Result[types.Error, struct{}, types.Error]
}
